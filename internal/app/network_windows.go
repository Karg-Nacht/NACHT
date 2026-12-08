// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"runtime"
	"time"
	"unsafe"

	psnet "github.com/shirou/gopsutil/v4/net"
	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
	"nacht/internal/scan"
)

type adapterRecord struct {
	Index       uint32   `json:"interface_index"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	MTU         uint32   `json:"mtu"`
	Addresses   []string `json:"addresses"`
	DNS         []string `json:"dns_servers"`
	Gateways    []string `json:"gateways"`
}

type routeRecord struct {
	Interface   uint32 `json:"interface_index"`
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Metric      uint32 `json:"metric"`
}

func scanAdapters(ctx context.Context, _ scan.Input) scan.Result {
	adapters, adapterErr := nativeAdapters()
	routes, routeErr := nativeRoutes()
	stats, statsErr := psnet.IOCountersWithContext(ctx, true)
	data := map[string]any{"adapters": adapters, "routes": routes, "counters": stats[:min(len(stats), inventoryLimit)]}
	return inventory(data, fmt.Sprintf("%d adapters and %d routes", len(adapters), len(routes)),
		windowsInventoryError(errors.Join(adapterErr, routeErr, statsErr, ctx.Err())))
}

func nativeAdapters() ([]adapterRecord, error) {
	size := uint32(16 << 10)
	for range 3 {
		if size > 1<<20 {
			break
		}
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		const includeGateway = 0x80
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, includeGateway, 0, first, &size)
		if errors.Is(err, windows.ERROR_BUFFER_OVERFLOW) {
			continue
		}
		if err != nil {
			return nil, err
		}
		values := []adapterRecord{}
		for p := first; p != nil && len(values) < 256; p = p.Next {
			status := "unknown"
			switch p.OperStatus {
			case 1:
				status = "up"
			case 2:
				status = "down"
			case 3:
				status = "testing"
			case 5:
				status = "dormant"
			case 6:
				status = "not present"
			case 7:
				status = "lower layer down"
			}
			v := adapterRecord{Index: p.IfIndex, Name: windows.UTF16PtrToString(p.FriendlyName),
				Description: windows.UTF16PtrToString(p.Description), Status: status, MTU: p.Mtu}
			for a := p.FirstUnicastAddress; a != nil && len(v.Addresses) < 256; a = a.Next {
				if ip := a.Address.IP(); ip != nil {
					v.Addresses = append(v.Addresses, fmt.Sprintf("%s/%d", ip, a.OnLinkPrefixLength))
				}
			}
			for a := p.FirstDnsServerAddress; a != nil && len(v.DNS) < 64; a = a.Next {
				if ip := a.Address.IP(); ip != nil {
					v.DNS = append(v.DNS, ip.String())
				}
			}
			for a := p.FirstGatewayAddress; a != nil && len(v.Gateways) < 64; a = a.Next {
				if ip := a.Address.IP(); ip != nil {
					v.Gateways = append(v.Gateways, ip.String())
				}
			}
			values = append(values, v)
		}
		runtime.KeepAlive(buf)
		return values, nil
	}
	return nil, errors.New("adapter buffer exceeded collection limit")
}

func nativeRoutes() ([]routeRecord, error) {
	var table *windows.MibIpForwardTable2
	if err := windows.GetIpForwardTable2(windows.AF_UNSPEC, &table); err != nil {
		return nil, err
	}
	if table == nil {
		return nil, errors.New("route table is unavailable")
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	rows := table.Rows()
	result := make([]routeRecord, 0, min(len(rows), inventoryLimit))
	for _, row := range rows[:min(len(rows), inventoryLimit)] {
		address := inetAddress(&row.DestinationPrefix.Prefix)
		if address == "" {
			continue
		}
		result = append(result, routeRecord{row.InterfaceIndex, fmt.Sprintf("%s/%d", address, row.DestinationPrefix.PrefixLength),
			inetAddress(&row.NextHop), row.Metric})
	}
	if len(rows) > inventoryLimit {
		return result, errors.New("route table exceeded collection limit")
	}
	return result, nil
}

func inetAddress(addr *windows.RawSockaddrInet) string {
	family := *(*uint16)(unsafe.Pointer(addr))
	switch family {
	case windows.AF_INET:
		v := (*windows.RawSockaddrInet4)(unsafe.Pointer(addr))
		return net.IP(v.Addr[:]).String()
	case windows.AF_INET6:
		v := (*windows.RawSockaddrInet6)(unsafe.Pointer(addr))
		return net.IP(v.Addr[:]).String()
	default:
		return ""
	}
}

type endpointInventory struct {
	rows    []endpointRecord
	err     error
	at      time.Time
	fields  []evidence.Observation
	windows *evidence.EndpointBatch
}

var endpointFamilies = []struct {
	protocol string
	family   uint32
	scope    string
}{
	{"tcp", windows.AF_INET, "tcp4"},
	{"tcp", windows.AF_INET6, "tcp6"},
	{"udp", windows.AF_INET, "udp4"},
	{"udp", windows.AF_INET6, "udp6"},
}

func (a *App) endpoints(ctx context.Context) endpointInventory {
	a.endpointMu.Lock()
	defer a.endpointMu.Unlock()
	if err := ctx.Err(); err != nil {
		return endpointInventory{err: err}
	}
	if time.Since(a.endpointCache.at) < 2*time.Second {
		return a.endpointCache
	}
	result := collectEndpointTables(ctx, false, nil)
	a.endpointCache = result
	return result
}

func collectEndpointTables(ctx context.Context, attributed bool, observe func(int, endpointRecord, time.Time, time.Time, evidence.Reason)) endpointInventory {
	var result endpointInventory
	for _, family := range endpointFamilies {
		if err := ctx.Err(); err != nil {
			result.err = errors.Join(result.err, err)
			return result
		}
		started := time.Now().UTC()
		connections, err := endpointTable(family.protocol, family.family, attributed)
		var attributionGap evidence.Reason
		if attributed && len(connections) == 0 && err != nil {
			attributionGap = windowsMissing(windowsInventoryError(err))
			started = time.Now().UTC()
			connections, err = endpointTable(family.protocol, family.family, false)
		}
		completed := time.Now().UTC()
		if observe != nil {
			for i, row := range connections {
				observe(len(result.rows)+i, row, started, completed, attributionGap)
			}
		}
		err = windowsInventoryError(err)
		result.rows = append(result.rows, connections...)
		result.err = errors.Join(result.err, err)
		o := evidence.Observation{Field: evidence.Field{ID: "endpoint_rows", Scope: family.scope}, Provider: "ip-helper"}
		o.SetTime(time.Now())
		count := int64(len(connections))
		switch {
		case err == nil:
			o.State, o.Value = evidence.Observed, &count
		case len(connections) != 0:
			o.State, o.Value, o.Reason = evidence.Incomplete, &count, evidence.Budget
		default:
			o.State, o.Reason, o.Native = evidence.Missing, windowsMissing(err), windowsErrorCode(err)
		}
		result.fields = append(result.fields, o)
	}
	result.at = time.Now()
	return result
}

type endpointFailure struct{ reason evidence.Reason }

func (e endpointFailure) Error() string { return "" }
func (e endpointFailure) Unwrap() error { return e.reason }

type endpointRecord struct {
	BoundAt  *time.Time `json:"-"`
	Protocol string     `json:"protocol"`
	Family   uint32     `json:"address_family"`
	Local    string     `json:"local_endpoint"`
	Remote   string     `json:"remote_endpoint,omitempty"`
	Status   string     `json:"status,omitempty"`
	Pid      int32      `json:"pid,omitempty"`
}

var ipHelper = windows.NewLazySystemDLL("iphlpapi.dll")
var tcpTable = ipHelper.NewProc("GetExtendedTcpTable")
var udpTable = ipHelper.NewProc("GetExtendedUdpTable")

func endpointTable(protocol string, family uint32, timestamps bool) ([]endpointRecord, error) {
	query, class := tcpTable, uintptr(5) // TCP_TABLE_OWNER_PID_ALL
	if protocol == "udp" {
		query, class = udpTable, 1
	}
	if timestamps {
		class = 8 // TCP_TABLE_OWNER_MODULE_ALL
		if protocol == "udp" {
			class = 2 // UDP_TABLE_OWNER_MODULE
		}
	}
	if err := query.Find(); err != nil {
		return nil, err
	}
	size := uint32(16 << 10)
	for range 3 {
		if size < 4 || size > 2<<20 {
			break
		}
		buf := make([]byte, size)
		status, _, _ := query.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, uintptr(family), class, 0)
		if status == uintptr(windows.ERROR_INSUFFICIENT_BUFFER) {
			continue
		}
		if status != 0 {
			return nil, fmt.Errorf("%s address family %d: %w", protocol, family, windows.Errno(status))
		}
		if size > uint32(len(buf)) {
			return nil, evidence.Malformed
		}
		return decodeEndpoints(buf[:size], protocol, family, timestamps)
	}
	return nil, fmt.Errorf("%s address family %d: endpoint table exceeded collection limit", protocol, family)
}

var tcpStates = [...]string{"UNKNOWN", "CLOSED", "LISTEN", "SYN_SENT", "SYN_RECEIVED", "ESTABLISHED", "FIN_WAIT_1", "FIN_WAIT_2",
	"CLOSE_WAIT", "CLOSING", "LAST_ACK", "TIME_WAIT", "DELETE_TCB"}

func decodeEndpoints(buf []byte, protocol string, family uint32, timestamps bool) ([]endpointRecord, error) {
	rowSize := 24
	if family == windows.AF_INET6 {
		rowSize = 56
	}
	if protocol == "udp" {
		rowSize = 12
		if family == windows.AF_INET6 {
			rowSize = 28
		}
	}
	headerSize, stride := 4, rowSize
	timestampOffset := 0
	if timestamps {
		// Owner-module rows add an 8-byte FILETIME and 16 opaque uint64s.
		// UDP adds a flags DWORD and padding before the opaque array.
		headerSize = 8
		timestampOffset = (rowSize + 7) &^ 7
		stride = timestampOffset + 8 + 16*8
		if protocol == "udp" {
			stride += 8
		}
	}
	if len(buf) < headerSize {
		return nil, fmt.Errorf("incomplete endpoint header%w", endpointFailure{evidence.Malformed})
	}
	count := int(binary.LittleEndian.Uint32(buf))
	if count > (len(buf)-headerSize)/stride {
		return nil, fmt.Errorf("incomplete endpoint rows%w", endpointFailure{evidence.Malformed})
	}
	result := make([]endpointRecord, 0, min(count, inventoryLimit))
	for i := range min(count, inventoryLimit) {
		row := buf[headerSize+i*stride : headerSize+(i+1)*stride]
		e := endpointRecord{Protocol: protocol, Family: family, Pid: int32(binary.LittleEndian.Uint32(row[rowSize-4:]))}
		if timestamps {
			raw := binary.LittleEndian.Uint64(row[timestampOffset:])
			const ticksPerSecond = 10_000_000
			const epochDifference = 11_644_473_600
			if raw >= epochDifference*ticksPerSecond && raw < 1<<63 {
				at := time.Unix(int64(raw/ticksPerSecond)-epochDifference, int64(raw%ticksPerSecond)*100).UTC()
				e.BoundAt = &at
			}
		}
		var state uint32
		switch {
		case family == windows.AF_INET6:
			e.Local = endpointAddress(row[:16], row[20:22], binary.LittleEndian.Uint32(row[16:20]))
			if protocol == "tcp" {
				e.Remote = endpointAddress(row[24:40], row[44:46], binary.LittleEndian.Uint32(row[40:44]))
				state = binary.LittleEndian.Uint32(row[48:52])
			}
		case protocol == "tcp":
			e.Local = endpointAddress(row[4:8], row[8:10], 0)
			e.Remote = endpointAddress(row[12:16], row[16:18], 0)
			state = binary.LittleEndian.Uint32(row[:4])
		default:
			e.Local = endpointAddress(row[:4], row[4:6], 0)
		}
		if protocol == "tcp" {
			e.Status = "UNKNOWN"
			if state < uint32(len(tcpStates)) {
				e.Status = tcpStates[state]
			}
			if e.Status == "LISTEN" {
				e.Remote = ""
			}
		}
		result = append(result, e)
	}
	if count > inventoryLimit {
		return result, fmt.Errorf("%s address family %d: %d endpoints reported; collected %d", protocol, family, count, inventoryLimit)
	}
	return result, nil
}

func endpointAddress(raw, port []byte, zone uint32) string {
	address := net.IP(raw).String()
	if zone != 0 {
		address += fmt.Sprintf("%%%d", zone)
	}
	return net.JoinHostPort(address, fmt.Sprint(binary.BigEndian.Uint16(port)))
}

func (a *App) scanEndpoints(ctx context.Context, input scan.Input) scan.Result {
	var snapshot endpointInventory
	if input.Extended {
		snapshot = a.waveEndpoints(ctx)
	} else {
		snapshot = a.endpoints(ctx)
	}
	result := inventory(snapshot.rows, fmt.Sprintf("%d TCP and UDP endpoints", len(snapshot.rows)), snapshot.err)
	if input.Extended {
		result.Observations = snapshot.fields
		if snapshot.windows != nil {
			result.Intelligence = &evidence.WindowsIntelligence{Network: snapshot.windows}
			result.Observations = append(append([]evidence.Observation{}, snapshot.fields...), endpointAttributionCoverage(*snapshot.windows, snapshot.fields)...)
		}
		result.Attempts = waveAttempts(a.Registry(), attributedEndpointSource)
		if snapshot.err != nil {
			for _, o := range snapshot.fields {
				if o.State == evidence.Observed || o.State == evidence.Incomplete {
					result.Missing = evidence.Partial
					break
				}
			}
		}
	}
	return result
}
