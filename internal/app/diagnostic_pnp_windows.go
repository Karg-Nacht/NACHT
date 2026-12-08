// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"nacht/internal/evidence"
)

var (
	deviceSetup           = windows.NewLazySystemDLL("setupapi.dll")
	deviceCM              = windows.NewLazySystemDLL("cfgmgr32.dll")
	deviceStatus          = deviceCM.NewProc("CM_Get_DevNode_Status")
	deviceProperty        = deviceSetup.NewProc("SetupDiGetDeviceRegistryPropertyW")
	deviceInstance        = deviceSetup.NewProc("SetupDiGetDeviceInstanceIdW")
	deviceDetails         = deviceSetup.NewProc("SetupDiGetDevicePropertyW")
	diagnosticIdentityKey = func() [32]byte { var key [32]byte; rand.Read(key[:]); return key }()
)

var pciLocationNumbers = regexp.MustCompile(`[0-9]+`)
var pciInstancePattern = regexp.MustCompile(`^PCI\\VEN_([0-9A-F]{4})&DEV_([0-9A-F]{4})(?:&[^\\]+)?\\[^\\]+$`)

func pciComponent(segment, bus, device, function, vendor, product uint64) string {
	if segment > 65535 || bus > 255 || device > 31 || function > 7 || vendor == 0 || vendor >= 65535 || product > 65535 {
		return ""
	}
	return fmt.Sprintf("%04x:%02x:%02x.%x/%04x:%04x", segment, bus, device, function, vendor, product)
}

func pnpPCIComponent(instance, location string, bus, address uint32) string {
	loc, dev := pciLocationNumbers.FindAllString(location, 5), pciInstancePattern.FindStringSubmatch(strings.ToUpper(instance))
	if !strings.HasPrefix(location, "PCI") || dev == nil || len(loc) < 3 || len(loc) > 4 {
		return ""
	}
	var fields [4]uint64
	for i, raw := range loc {
		value, err := strconv.ParseUint(raw, 10, 16)
		if err != nil {
			return ""
		}
		fields[4-len(loc)+i] = value
	}
	// LocationInfo is localized. Confirm the last three fields against the
	// language-independent bus and address before using its optional segment.
	if fields[1] != uint64(bus) || fields[2] != uint64(address>>16) || fields[3] != uint64(address&0xffff) {
		return ""
	}
	vendor, _ := strconv.ParseUint(dev[1], 16, 16)
	product, _ := strconv.ParseUint(dev[2], 16, 16)
	return pciComponent(fields[0], fields[1], fields[2], fields[3], vendor, product)
}

func pnpLastArrival(set windows.DevInfo, node *windows.DevInfoData) time.Time {
	if deviceDetails.Find() != nil {
		return time.Time{}
	}
	// DEVPKEY_Device_LastArrivalDate from the Windows SDK.
	key := windows.DEVPROPKEY{FmtID: windows.DEVPROPGUID{Data1: 0x83da6326, Data2: 0x97a6, Data3: 0x4088,
		Data4: [8]byte{0x94, 0x53, 0xa1, 0x92, 0x3f, 0x57, 0x3b, 0x29}}, PID: 102}
	var value windows.Filetime
	var kind, used uint32
	ok, _, _ := deviceDetails.Call(uintptr(set), uintptr(unsafe.Pointer(node)), uintptr(unsafe.Pointer(&key)),
		uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value), uintptr(unsafe.Pointer(&used)), 0)
	if ok == 0 || kind != uint32(windows.DEVPROP_TYPE_FILETIME) || used != uint32(unsafe.Sizeof(value)) || value.HighDateTime == 0 {
		return time.Time{}
	}
	return time.Unix(0, value.Nanoseconds()).UTC()
}

func privateIdentity(kind, raw string) string {
	mac := hmac.New(sha256.New, diagnosticIdentityKey[:])
	mac.Write([]byte(kind + "\x00" + strings.ToUpper(raw)))
	return fmt.Sprintf("%s-%x", kind, mac.Sum(nil)[:12])
}

func pnpInstance(set windows.DevInfo, dev *windows.DevInfoData) (string, error) {
	var buf [512]uint16
	ok, _, err := deviceInstance.Call(uintptr(set), uintptr(unsafe.Pointer(dev)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if ok == 0 {
		return "", err
	}
	value := windows.UTF16ToString(buf[:])
	if value == "" {
		return "", evidence.Malformed
	}
	return value, nil
}

func pnpProperty(set windows.DevInfo, dev *windows.DevInfoData, property windows.SPDRP) (string, error) {
	var buf [1024]uint16
	var kind, n uint32
	ok, _, err := deviceProperty.Call(uintptr(set), uintptr(unsafe.Pointer(dev)), uintptr(property), uintptr(unsafe.Pointer(&kind)),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)*2), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		if errors.Is(err, windows.ERROR_INVALID_DATA) {
			return "", evidence.ObjectAbsent
		}
		return "", err
	}
	if n > uint32(len(buf)*2) || n%2 != 0 || kind != windows.REG_SZ && kind != windows.REG_MULTI_SZ {
		return "", evidence.Malformed
	}
	return windows.UTF16ToString(buf[:n/2]), nil
}

func collectPnP(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	present := map[string]bool{}
	presentSince := time.Now().UTC()
	active, err := windows.SetupDiGetClassDevsEx(nil, "", 0, windows.DIGCF_ALLCLASSES|windows.DIGCF_PRESENT, 0, "")
	if err == nil {
		defer active.Close()
		err = eachPnP(ctx, active, func(i int, node *windows.DevInfoData) error {
			id, err := pnpInstance(active, node)
			if err == nil {
				present[id] = true
			}
			return err
		})
	}
	presentErr := err
	all, err := windows.SetupDiGetClassDevsEx(nil, "", 0, windows.DIGCF_ALLCLASSES, 0, "")
	if err != nil {
		return nil, err
	}
	defer all.Close()
	rows := []evidence.DiagnosticRow{}
	packages := map[string]bool{}
	catalogQueries := 0
	err = eachPnP(ctx, all, func(i int, node *windows.DevInfoData) error {
		if len(rows) >= evidence.DiagnosticRowLimit-2 {
			return evidence.Budget
		}
		name, idErr := pnpInstance(all, node)
		id := privateIdentity("device", name)
		if idErr != nil {
			id = fmt.Sprintf("unresolved-device-%d", i)
		}
		row := factRow(id)
		fact(row, "kind", "device_node")
		fact(row, "class_guid", node.ClassGUID.String())
		switch {
		case idErr != nil:
			row.Missing["instance_identity"] = diagnosticMissing(idErr)
			row.Missing["present"] = diagnosticMissing(idErr)
		case present[name]:
			fact(row, "present", true)
			if strings.HasPrefix(strings.ToUpper(name), "PCI\\") {
				location, _ := pnpProperty(all, node, windows.SPDRP_LOCATION_INFORMATION)
				rawBus, _ := all.DeviceRegistryProperty(node, windows.SPDRP_BUSNUMBER)
				rawAddress, _ := all.DeviceRegistryProperty(node, windows.SPDRP_ADDRESS)
				bus, busOK := rawBus.(uint32)
				address, addressOK := rawAddress.(uint32)
				if key := pnpPCIComponent(name, location, bus, address); busOK && addressOK && key != "" {
					row.DeviceInstance = strings.ToUpper(name)
					fact(row, "pci_component", key)
					fact(row, "presence_snapshot_started_at", presentSince.Format(time.RFC3339Nano))
					if arrival := pnpLastArrival(all, node); !arrival.IsZero() {
						fact(row, "last_arrival_at", arrival.Format(time.RFC3339Nano))
					}
				}
			}
		case presentErr != nil:
			row.Missing["present"] = evidence.Partial
		default:
			fact(row, "present", false)
		}
		for key, prop := range map[string]windows.SPDRP{"hardware_id": windows.SPDRP_HARDWAREID, "device_class": windows.SPDRP_CLASS, "service": windows.SPDRP_SERVICE} {
			value, err := pnpProperty(all, node, prop)
			if err != nil {
				row.Missing[key] = diagnosticMissing(err)
			} else if key == "hardware_id" {
				if parts := strings.Split(value, "\\"); len(parts) == 2 && reviewedHardwareBus(parts[0]) {
					fact(row, key, value)
				} else {
					row.Missing[key] = evidence.Unsupported
				}
			} else {
				textFact(row, key, value, evidence.ObjectAbsent)
			}
		}
		var status, problem uint32
		cr, _, _ := deviceStatus.Call(uintptr(unsafe.Pointer(&status)), uintptr(unsafe.Pointer(&problem)), uintptr(node.DevInst), 0)
		if cr == 0 {
			fact(row, "devnode_status", fmt.Sprintf("0x%08x", status))
			if status&0x400 != 0 {
				fact(row, "problem_code", problem)
			}
		} else {
			reason := evidence.Unknown
			if cr == 0x0d {
				reason = evidence.ObjectAbsent
			}
			if cr == 0x33 {
				reason = evidence.Restricted
			}
			row.Missing["devnode_status"] = reason
			row.Native = &evidence.NativeCode{Domain: "config_manager", Code: uint32(cr)}
			if cr == 0x0d && !present[name] && presentErr == nil {
				fact(row, "device_node_state", "installed_without_current_devnode")
			}
		}
		handle, err := all.OpenDevRegKey(node, windows.DICS_FLAG_GLOBAL, 0, windows.DIREG_DRV, windows.KEY_QUERY_VALUE)
		if err == nil {
			key := registry.Key(handle)
			inf, _, infErr := key.GetStringValue("InfPath")
			if infErr == nil && inf == filepath.Base(inf) && strings.HasSuffix(strings.ToLower(inf), ".inf") {
				pkg := strings.ToLower(inf)
				fact(row, "driver_package", pkg)
				if !packages[pkg] {
					packages[pkg] = true
					driver := factRow("package-" + pkg)
					fact(driver, "kind", "installed_driver_package")
					for field, value := range map[string]string{"provider": "ProviderName", "version": "DriverVersion", "section": "InfSection"} {
						raw, _, err := key.GetStringValue(value)
						if err != nil {
							driver.Missing[field] = diagnosticMissing(err)
						} else {
							textFact(driver, field, raw, evidence.Unknown)
						}
					}
					driver.Missing["catalog_signature"] = evidence.Unknown
					if catalogQueries < 64 {
						catalogQueries++
						catalog, err := infCatalog(pkg)
						if err != nil {
							driver.Missing["declared_catalog"] = diagnosticMissing(err)
						} else {
							textFact(driver, "declared_catalog", catalog, evidence.ObjectAbsent)
						}
					} else {
						driver.Missing["declared_catalog"] = evidence.Budget
					}
					rows = append(rows, driver)
				}
			} else if infErr != nil {
				row.Missing["driver_package"] = diagnosticMissing(infErr)
			} else {
				row.Missing["driver_package"] = evidence.Malformed
			}
			key.Close()
		} else {
			row.Missing["driver_package"] = diagnosticMissing(err)
		}
		row.Missing["driver_loaded"] = evidence.Unknown
		rows = append(rows, row)
		if i%64 == 63 {
			publishDiagnostic(ctx, rows)
		}
		return nil
	})
	return rows, errors.Join(err, presentErr)
}

type originalInfInfo struct {
	size    uint32
	name    [260]uint16
	catalog [260]uint16
}

func infCatalog(inf string) (string, error) {
	if inf != filepath.Base(inf) || strings.ContainsAny(inf, `:/\`) || !strings.HasSuffix(inf, ".inf") {
		return "", evidence.Malformed
	}
	root, err := windows.GetWindowsDirectory()
	if err != nil {
		return "", err
	}
	name := windows.StringToUTF16Ptr(filepath.Join(root, "INF", inf))
	get := deviceSetup.NewProc("SetupGetInfInformationW")
	var n uint32
	ok, _, err := get.Call(uintptr(unsafe.Pointer(name)), 2, 0, 0, uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return "", err
	}
	if n < 8 || n > 16<<10 {
		return "", evidence.Malformed
	}
	data := make([]byte, n)
	ok, _, err = get.Call(uintptr(unsafe.Pointer(name)), 2, uintptr(unsafe.Pointer(&data[0])), uintptr(n), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return "", err
	}
	var file originalInfInfo
	file.size = uint32(unsafe.Sizeof(file))
	query := deviceSetup.NewProc("SetupQueryInfOriginalFileInformationW")
	ok, _, err = query.Call(uintptr(unsafe.Pointer(&data[0])), 0, 0, uintptr(unsafe.Pointer(&file)))
	if ok == 0 {
		return "", err
	}
	catalog := windows.UTF16ToString(file.catalog[:])
	if catalog != "" && catalog != filepath.Base(catalog) {
		return "", evidence.Malformed
	}
	return catalog, nil
}

func eachPnP(ctx context.Context, set windows.DevInfo, visit func(int, *windows.DevInfoData) error) error {
	var failure error
	for i := 0; i < inventoryLimit; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		node, err := set.EnumDeviceInfo(i)
		if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
			return failure
		}
		if err != nil {
			return err
		}
		err = visit(i, node)
		if errors.Is(err, evidence.Budget) {
			return err
		}
		if err != nil && failure == nil {
			failure = err
		}
	}
	return evidence.Budget
}

func reviewedHardwareBus(bus string) bool {
	switch strings.ToUpper(bus) {
	case "PCI", "USB", "HDAUDIO", "ACPI", "HID":
		return true
	}
	return false
}
