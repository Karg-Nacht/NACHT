// SPDX-License-Identifier: GPL-3.0-only

package security

import (
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

func IsPEPath(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".dll", ".sys", ".com", ".scr":
		return true
	default:
		return false
	}
}

func LocalPath(path string) bool {
	vol := filepath.VolumeName(path)
	return filepath.IsAbs(path) && len(vol) == 2 && vol[1] == ':' &&
		!strings.ContainsAny(path[2:], ":*?") &&
		windows.GetDriveType(windows.StringToUTF16Ptr(vol+`\`)) == windows.DRIVE_FIXED
}

func under(path, base string) bool {
	if base == "" {
		return false
	}
	path, base = strings.ToLower(filepath.Clean(path)), strings.ToLower(filepath.Clean(base))
	return path == base || strings.HasPrefix(path, strings.TrimRight(base, `\`)+`\`)
}

const InspectionPathLimit = 384

type fileVersion struct {
	Volume, IndexHigh, IndexLow uint32
	Size, Changed, Modified     int64
	Created                     windows.Filetime
}

type fileBasicInfo struct {
	Created, Accessed, Modified, Changed int64
	Attributes                           uint32
	_                                    uint32
}

func (v fileVersion) identity() string {
	return fmt.Sprintf("%08x/%08x%08x/%d", v.Volume, v.IndexHigh, v.IndexLow, v.Created.Nanoseconds())
}

func fileVersionOf(handle windows.Handle, size int64) (fileVersion, bool) {
	var file windows.ByHandleFileInformation
	var basic fileBasicInfo
	if windows.GetFileInformationByHandle(handle, &file) != nil ||
		windows.GetFileInformationByHandleEx(handle, windows.FileBasicInfo, (*byte)(unsafe.Pointer(&basic)), uint32(unsafe.Sizeof(basic))) != nil ||
		basic.Changed == 0 || file.FileIndexHigh == 0 && file.FileIndexLow == 0 {
		return fileVersion{}, false
	}
	return fileVersion{file.VolumeSerialNumber, file.FileIndexHigh, file.FileIndexLow, size, basic.Changed, basic.Modified, file.CreationTime}, true
}

type inspectedFileKey struct {
	Path                         string
	Version                      fileVersion
	Hash, TemporaryPaths, Strict bool
}

type FileCache struct {
	mu    sync.RWMutex
	files map[inspectedFileKey]File
}

// Inspect reads one file and returns the SHA-256 bytes charged to this inspection.
// Only intact results for the same opened file version and policy may be reused.
func (c *FileCache) Inspect(ctx context.Context, path string, maximumHash int64, temporaryPaths bool) (File, int64) {
	return c.inspect(ctx, path, maximumHash, temporaryPaths, false)
}

// InspectIdentified binds the inspected handle to the exact local pathname.
func (c *FileCache) InspectIdentified(ctx context.Context, path string, maximumHash int64, temporaryPaths bool) (File, int64) {
	return c.inspect(ctx, path, maximumHash, temporaryPaths, true)
}

func (c *FileCache) inspect(ctx context.Context, path string, maximumHash int64, temporaryPaths, strict bool) (File, int64) {
	state := File{Signature: "unavailable", Issue: evidence.Unsupported}
	if !IsPEPath(path) || !LocalPath(path) {
		state.Restriction = "Target is not an absolute executable on a local fixed drive"
		return state, 0
	}
	path = filepath.Clean(path)
	if err := inspectPathComponents(ctx, path); err != nil {
		state.Restriction = err.Error()
		if !errors.Is(err, errReparsePoint) && !errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			state.Issue = evidence.FromError(err)
		}
		if errors.Is(err, os.ErrNotExist) {
			exists := false
			state.Exists, state.Issue = &exists, evidence.ObjectAbsent
		}
		return state, 0
	}
	var f *os.File
	var err error
	if strict {
		f, err = openIdentified(path)
	} else {
		f, err = os.Open(path)
	}
	if err != nil {
		state.Restriction = err.Error()
		state.Issue = evidence.FromError(err)
		return state, 0
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		state.Restriction = "File metadata or regular file is unavailable"
		return state, 0
	}
	ok := true
	mod := info.ModTime().UTC()
	state.Exists, state.Size, state.Modified = &ok, info.Size(), &mod
	var created windows.Filetime
	handle := windows.Handle(f.Fd())
	version, comparable := fileVersionOf(handle, info.Size())
	if strict && !comparable {
		state.Issue = evidence.WindowInsufficient
		return state, 0
	}
	state.Issue = ""
	hash := maximumHash > 0 && info.Size() <= maximumHash
	key := inspectedFileKey{Path: strings.ToLower(path), Version: version, Hash: hash, TemporaryPaths: temporaryPaths, Strict: strict}
	if comparable {
		c.mu.RLock()
		cached, ok := c.files[key]
		c.mu.RUnlock()
		if ok {
			cached.HashTime = 0
			return cached, 0
		}
	}
	if comparable {
		created = version.Created
	} else {
		_ = windows.GetFileTime(handle, &created, nil, nil)
	}
	if created != (windows.Filetime{}) {
		date := time.Unix(0, created.Nanoseconds()).UTC()
		state.Created = &date
	}
	windowsDir, _ := windows.GetWindowsDirectory()
	state.Temporary = temporaryPaths && (under(path, os.TempDir()) || windowsDir != "" && under(path, filepath.Join(windowsDir, "Temp")))
	state.UserLocation = under(path, os.Getenv("USERPROFILE"))
	if header, err := pe.NewFile(f); err == nil {
		state.PEMachine = fmt.Sprintf("0x%04x", header.Machine)
		header.Close()
	}
	if ctx.Err() == nil && info.Size() <= 256<<20 {
		verifySignature(path, handle, &state)
		if strict && ctx.Err() == nil {
			state.FileVersion, state.ProductVersion = fixedVersions(path)
		}
	}
	var charged int64
	if hash && ctx.Err() == nil {
		var started time.Time
		if strict {
			started = time.Now()
		}
		if value, err := hashFile(ctx, f, info.Size()); err == nil {
			state.SHA256 = value
		} else {
			state.Restriction = err.Error()
			state.HashIssue = evidence.FromError(err)
		}
		if strict {
			state.HashTime = time.Since(started)
			charged = info.Size() // Reserve the entire attempted read, including interrupted reads.
		}
	} else if err := ctx.Err(); err != nil {
		state.HashIssue = evidence.FromError(err)
	} else {
		state.HashIssue = evidence.Budget
	}
	after, err := f.Stat()
	changed := err != nil || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime())
	if comparable {
		current, ok := fileVersionOf(handle, info.Size())
		changed = changed || !ok || version != current
	}
	if strict && !changed {
		reopened, err := openIdentified(path)
		if err != nil {
			changed = true
		} else {
			current, ok := fileVersionOf(windows.Handle(reopened.Fd()), info.Size())
			reopened.Close()
			changed = !ok || version != current
		}
	}
	if changed {
		state.Issue, state.HashIssue = evidence.WindowInsufficient, evidence.WindowInsufficient
		state.Signature, state.SignatureCode, state.SignatureSource, state.SHA256, state.Publisher = "unavailable", "", "", "", ""
		state.CertNotBefore, state.CertNotAfter = nil, nil
		state.FileVersion, state.ProductVersion = "", ""
		state.Restriction = "Executable changed during inspection"
	}
	if strict && !changed && ctx.Err() == nil {
		state.LocalIdentity, state.LocalChanged = version.identity(), version.Changed
	} else if strict && ctx.Err() != nil {
		state.Issue = evidence.FromError(ctx.Err())
	}
	if comparable && ctx.Err() == nil && state.Signature != "unavailable" && (!hash || state.SHA256 != "") {
		c.mu.Lock()
		if c.files == nil {
			c.files = make(map[inspectedFileKey]File)
		}
		// Up to four executable inventory checks can share this cache.
		// Keep their combined per-check allowance so a large service list
		// cannot prevent process or startup checks from caching duplicates.
		if len(c.files) < 4*InspectionPathLimit {
			c.files[key] = state
		}
		c.mu.Unlock()
	}
	if !strict && state.SHA256 != "" {
		charged = state.Size
	}
	return state, charged
}

var errReparsePoint = errors.New("Executable path contains a reparse point")

func inspectPathComponents(ctx context.Context, path string) error {
	dir := path[:3]
	for _, part := range strings.Split(path[3:], `\`) {
		if err := ctx.Err(); err != nil {
			return err
		}
		dir = filepath.Join(dir, part)
		ptr, err := windows.UTF16PtrFromString(dir)
		if err != nil {
			return err
		}
		flags, err := windows.GetFileAttributes(ptr)
		if err != nil {
			return err
		}
		if flags&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return errReparsePoint
		}
	}
	return nil
}

// OpenIdentifiedLocalFile opens a regular fixed-drive file with its pathname
// verified by the handle. Callers own the returned handle.
func OpenIdentifiedLocalFile(ctx context.Context, path string) (*os.File, error) {
	if !LocalPath(path) {
		return nil, evidence.Unsupported
	}
	path = filepath.Clean(path)
	if err := inspectPathComponents(ctx, path); err != nil {
		return nil, err
	}
	return openIdentified(path)
}

func VerifyIdentifiedFile(ctx context.Context, path string, want *File) error {
	if want == nil || want.LocalIdentity == "" || want.LocalChanged == 0 || want.Issue.Valid() {
		return evidence.WindowInsufficient
	}
	f, err := OpenIdentifiedLocalFile(ctx, path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	got, ok := fileVersionOf(windows.Handle(f.Fd()), info.Size())
	if !ok || info.Size() != want.Size || got.identity() != want.LocalIdentity || got.Changed != want.LocalChanged {
		return evidence.WindowInsufficient
	}
	return ctx.Err()
}

func openIdentified(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	var info windows.ByHandleFileInformation
	var final [32768]uint16
	n, err := windows.GetFinalPathNameByHandle(h, &final[0], uint32(len(final)), 0)
	if err != nil || n >= uint32(len(final)) || windows.GetFileInformationByHandle(h, &info) != nil ||
		info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 ||
		!strings.EqualFold(strings.TrimPrefix(windows.UTF16ToString(final[:min(n, uint32(len(final)))]), `\\?\`), path) {
		windows.CloseHandle(h)
		return nil, evidence.WindowInsufficient
	}
	return os.NewFile(uintptr(h), path), nil
}

func fixedVersions(path string) (string, string) {
	var zero windows.Handle
	size, err := windows.GetFileVersionInfoSize(path, &zero)
	if err != nil || size == 0 || size > 64<<10 {
		return "", ""
	}
	buf := make([]byte, size)
	if windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&buf[0])) != nil {
		return "", ""
	}
	var info *windows.VS_FIXEDFILEINFO
	var length uint32
	if windows.VerQueryValue(unsafe.Pointer(&buf[0]), `\`, unsafe.Pointer(&info), &length) != nil ||
		info == nil || uintptr(length) < unsafe.Sizeof(*info) {
		return "", ""
	}
	start, end, address := uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&buf[0]))+uintptr(len(buf)), uintptr(unsafe.Pointer(info))
	if address < start || address > end || end-address < unsafe.Sizeof(*info) || info.Signature != 0xfeef04bd {
		return "", ""
	}
	version := func(ms, ls uint32) string { return fmt.Sprintf("%d.%d.%d.%d", ms>>16, ms&0xffff, ls>>16, ls&0xffff) }
	file, product := version(info.FileVersionMS, info.FileVersionLS), version(info.ProductVersionMS, info.ProductVersionLS)
	runtime.KeepAlive(buf)
	return file, product
}

func hashFile(ctx context.Context, f *os.File, size int64) (string, error) {
	h := sha256.New()
	reader := io.NewSectionReader(f, 0, size)
	buf := make([]byte, 128<<10)
	var read int64
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := reader.Read(buf)
		read += int64(n)
		h.Write(buf[:n])
		if errors.Is(err, io.EOF) && read == size {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
	}
}

func verifySignature(path string, handle windows.Handle, state *File) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	file := windows.WinTrustFileInfo{FilePath: name, File: handle}
	file.Size = uint32(unsafe.Sizeof(file))
	err = trust(windows.WTD_CHOICE_FILE, unsafe.Pointer(&file), state)
	runtime.KeepAlive(file)
	state.SignatureSource = "embedded"
	switch {
	case err == nil:
		state.Signature = "valid"
	case errors.Is(err, windows.Errno(windows.TRUST_E_BAD_DIGEST)):
		state.Signature = "digest_mismatch"
	case errors.Is(err, windows.Errno(windows.TRUST_E_NOSIGNATURE)):
		state.Signature, state.SignatureSource = "unavailable", ""
		noCatalog := 0
		for _, algorithm := range []string{"SHA256", "SHA1"} {
			verified, catalogErr := catalogTrust(name, handle, algorithm, state)
			if verified {
				return
			}
			if catalogErr == nil {
				noCatalog++
			} else {
				state.SignatureCode = catalogErr.Error()
			}
		}
		if noCatalog == 2 {
			state.Signature, state.SignatureCode = "unsigned", ""
		}
		return
	case errors.Is(err, windows.Errno(windows.CERT_E_EXPIRED)), errors.Is(err, windows.Errno(windows.TRUST_E_EXPLICIT_DISTRUST)),
		errors.Is(err, windows.Errno(windows.CERT_E_UNTRUSTEDROOT)):
		state.Signature = "untrusted"
	}
	if err != nil {
		state.SignatureCode = err.Error()
	}
}

func trust(choice uint32, subject unsafe.Pointer, state *File) error {
	data := windows.WinTrustData{UIChoice: windows.WTD_UI_NONE, UnionChoice: choice,
		FileOrCatalogOrBlobOrSgnrOrCert: subject, StateAction: windows.WTD_STATEACTION_VERIFY,
		ProvFlags: windows.WTD_CACHE_ONLY_URL_RETRIEVAL | windows.WTD_REVOCATION_CHECK_NONE}
	data.Size = uint32(unsafe.Sizeof(data))
	err := windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	readCertificate(data.StateData, state)
	data.StateAction = windows.WTD_STATEACTION_CLOSE
	_ = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	return err
}

type trustCatalogInfo struct {
	size, version                  uint32
	catalog, memberTag, memberPath *uint16
	handle                         windows.Handle
	digest                         *byte
	digestSize                     uint32
	context                        uintptr
	admin                          windows.Handle
}

type catalogFile struct {
	size uint32
	path [windows.MAX_PATH]uint16
}

var catalogAcquire = trustDLL.NewProc("CryptCATAdminAcquireContext2")
var catalogRelease = trustDLL.NewProc("CryptCATAdminReleaseContext")
var catalogHash = trustDLL.NewProc("CryptCATAdminCalcHashFromFileHandle2")
var catalogEnum = trustDLL.NewProc("CryptCATAdminEnumCatalogFromHash")
var catalogInfo = trustDLL.NewProc("CryptCATCatalogInfoFromContext")
var catalogReleaseItem = trustDLL.NewProc("CryptCATAdminReleaseCatalogContext")

func catalogTrust(name *uint16, handle windows.Handle, algorithm string, state *File) (bool, error) {
	for _, proc := range []*windows.LazyProc{catalogAcquire, catalogRelease, catalogHash, catalogEnum, catalogInfo, catalogReleaseItem} {
		if err := proc.Find(); err != nil {
			return false, err
		}
	}
	var admin windows.Handle
	driver := windows.GUID{Data1: 0xf750e6c3, Data2: 0x38ee, Data3: 0x11d1, Data4: [8]byte{0x85, 0xe5, 0, 0xc0, 0x4f, 0xc2, 0x95, 0xee}}
	hashName := windows.StringToUTF16Ptr(algorithm)
	ok, _, err := catalogAcquire.Call(uintptr(unsafe.Pointer(&admin)), uintptr(unsafe.Pointer(&driver)), uintptr(unsafe.Pointer(hashName)), 0, 0)
	if ok == 0 {
		return false, err
	}
	defer catalogRelease.Call(uintptr(admin), 0)
	digest := make([]byte, 64)
	length := uint32(len(digest))
	ok, _, err = catalogHash.Call(uintptr(admin), uintptr(handle), uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&digest[0])), 0)
	if ok == 0 {
		return false, err
	}
	if length == 0 || length > uint32(len(digest)) {
		return false, errors.New("invalid catalog hash length")
	}
	item, _, err := catalogEnum.Call(uintptr(admin), uintptr(unsafe.Pointer(&digest[0])), uintptr(length), 0, 0)
	if item == 0 {
		if errors.Is(err, windows.ERROR_NOT_FOUND) || errors.Is(err, windows.ERROR_SUCCESS) {
			return false, nil
		}
		return false, err
	}
	defer catalogReleaseItem.Call(uintptr(admin), item, 0)
	var file catalogFile
	file.size = uint32(unsafe.Sizeof(file))
	ok, _, err = catalogInfo.Call(item, uintptr(unsafe.Pointer(&file)), 0)
	if ok == 0 {
		return false, err
	}
	tag := windows.StringToUTF16Ptr(strings.ToUpper(hex.EncodeToString(digest[:length])))
	catalog := trustCatalogInfo{catalog: &file.path[0], memberTag: tag, memberPath: name,
		handle: handle, digest: &digest[0], digestSize: length, admin: admin}
	catalog.size = uint32(unsafe.Sizeof(catalog))
	if err := trust(windows.WTD_CHOICE_CATALOG, unsafe.Pointer(&catalog), state); err != nil {
		return false, err
	}
	state.Signature, state.SignatureSource, state.SignatureCode = "valid", "windows_catalog", ""
	return true, nil
}

type trustCertificate struct {
	size    uint32
	context *windows.CertContext
}

var trustDLL = windows.NewLazySystemDLL("wintrust.dll")
var trustProvider = trustDLL.NewProc("WTHelperProvDataFromStateData")
var trustSigner = trustDLL.NewProc("WTHelperGetProvSignerFromChain")
var trustCert = trustDLL.NewProc("WTHelperGetProvCertFromChain")

func readCertificate(stateHandle windows.Handle, state *File) {
	if stateHandle == 0 || trustProvider.Find() != nil || trustSigner.Find() != nil || trustCert.Find() != nil {
		return
	}
	result, _, _ := trustProvider.Call(uintptr(stateHandle))
	if result == 0 {
		return
	}
	signer, _, _ := trustSigner.Call(result, 0, 0, 0)
	if signer == 0 {
		return
	}
	// The WinTrust state owns the certificate until WTD_STATEACTION_CLOSE.
	certAddress, _, _ := trustCert.Call(signer, 0)
	cert := nativeCertificate(certAddress)
	if cert == nil || cert.context == nil {
		return
	}
	name := make([]uint16, 512)
	windows.CertGetNameString(cert.context, windows.CERT_NAME_SIMPLE_DISPLAY_TYPE, 0, nil, &name[0], uint32(len(name)))
	state.Publisher = windows.UTF16ToString(name)
	if info := cert.context.CertInfo; info != nil {
		from := time.Unix(0, info.NotBefore.Nanoseconds()).UTC()
		until := time.Unix(0, info.NotAfter.Nanoseconds()).UTC()
		state.CertNotBefore, state.CertNotAfter = &from, &until
	}
}

func nativeCertificate(address uintptr) *trustCertificate {
	return *(**trustCertificate)(unsafe.Pointer(&address))
}
