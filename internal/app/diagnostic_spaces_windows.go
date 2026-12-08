// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"nacht/internal/evidence"
)

const storageNamespace = `root\Microsoft\Windows\Storage`

type storagePool struct {
	ObjectId     string
	IsPrimordial *bool
	HealthStatus *uint16
	Size         *uint64
}
type spacesPhysicalDisk struct {
	ObjectId                         string
	MediaType, BusType, HealthStatus *uint16
	Size                             *uint64
}
type spacesVirtualDisk struct {
	ObjectId, ResiliencySettingName                          string
	NumberOfDataCopies, PhysicalDiskRedundancy, HealthStatus *uint16
	Size                                                     *uint64
}

func collectStorageSpaces(ctx context.Context, a *App) ([]evidence.DiagnosticRow, error) {
	pools, err := readWMI[storagePool](ctx, a.Registry(), "SELECT ObjectId, IsPrimordial, HealthStatus, Size FROM MSFT_StoragePool", storageNamespace)
	if err != nil && len(pools) == 0 {
		return nil, err
	}
	rows := []evidence.DiagnosticRow{}
	poolIDs := map[string]bool{}
	for _, pool := range pools[:min(len(pools), 64)] {
		if pool.IsPrimordial == nil || *pool.IsPrimordial || pool.ObjectId == "" {
			continue
		}
		poolIDs[strings.ToUpper(pool.ObjectId)] = true
		row := factRow(privateIdentity("pool", pool.ObjectId))
		fact(row, "kind", "storage_pool")
		optionalMetric(row, "size_bytes", pool.Size)
		optionalMetric(row, "storage_health_status", pool.HealthStatus)
		rows = append(rows, row)
	}
	if len(pools) > 64 {
		err = errors.Join(err, evidence.Budget)
	}
	if len(rows) == 0 {
		return rows, err
	}
	publishDiagnostic(ctx, rows)
	virtual, vErr := readWMI[spacesVirtualDisk](ctx, a.Registry(), "SELECT ObjectId, ResiliencySettingName, NumberOfDataCopies, PhysicalDiskRedundancy, HealthStatus, Size FROM MSFT_VirtualDisk", storageNamespace)
	disks, dErr := readWMI[spacesPhysicalDisk](ctx, a.Registry(), "SELECT ObjectId, MediaType, BusType, HealthStatus, Size FROM MSFT_PhysicalDisk", storageNamespace)
	nodeIDs := map[string]bool{}
	for _, disk := range virtual[:min(len(virtual), 128)] {
		if disk.ObjectId == "" {
			continue
		}
		nodeIDs["virtual/"+strings.ToUpper(disk.ObjectId)] = true
		row := factRow(privateIdentity("virtual", disk.ObjectId))
		fact(row, "kind", "virtual_disk")
		textFact(row, "resiliency", disk.ResiliencySettingName, evidence.Unknown)
		optionalMetric(row, "data_copies", disk.NumberOfDataCopies)
		optionalMetric(row, "physical_disk_redundancy", disk.PhysicalDiskRedundancy)
		optionalMetric(row, "size_bytes", disk.Size)
		optionalMetric(row, "storage_health_status", disk.HealthStatus)
		rows = append(rows, row)
	}
	for _, disk := range disks[:min(len(disks), 128)] {
		if disk.ObjectId == "" {
			continue
		}
		nodeIDs["physical/"+strings.ToUpper(disk.ObjectId)] = true
		row := factRow(privateIdentity("physical", disk.ObjectId))
		fact(row, "kind", "physical_disk")
		optionalMetric(row, "size_bytes", disk.Size)
		optionalMetric(row, "media_type", disk.MediaType)
		optionalMetric(row, "bus_type", disk.BusType)
		optionalMetric(row, "storage_health_status", disk.HealthStatus)
		rows = append(rows, row)
	}
	err = errors.Join(err, vErr, dErr)
	if len(virtual) > 128 || len(disks) > 128 {
		err = errors.Join(err, evidence.Budget)
	}
	publishDiagnostic(ctx, rows)
	for _, kind := range []string{"StoragePoolToPhysicalDisk", "StoragePoolToVirtualDisk", "VirtualDiskToPhysicalDisk"} {
		const maxEdges = 128
		type link struct{ StoragePool, PhysicalDisk, VirtualDisk string }
		properties := map[string]string{"StoragePoolToPhysicalDisk": "StoragePool, PhysicalDisk", "StoragePoolToVirtualDisk": "StoragePool, VirtualDisk", "VirtualDiskToPhysicalDisk": "VirtualDisk, PhysicalDisk"}[kind]
		edges, edgeErr := readWMI[link](ctx, a.Registry(), "SELECT "+properties+" FROM MSFT_"+kind, storageNamespace)
		if len(edges) > maxEdges {
			edgeErr = errors.Join(edgeErr, evidence.Budget)
		}
		err = errors.Join(err, edgeErr)
		for index, edge := range edges[:min(len(edges), maxEdges)] {
			pool, virtual, physical := storageObjectKey(edge.StoragePool), storageObjectKey(edge.VirtualDisk), storageObjectKey(edge.PhysicalDisk)
			if pool != "" && !poolIDs[strings.ToUpper(pool)] {
				continue
			}
			row := factRow(fmt.Sprintf("%s-%d", kind, index))
			fact(row, "kind", "storage_spaces_relationship")
			for key, id := range map[string]string{"pool": pool, "virtual": virtual, "physical": physical} {
				if id == "" {
					continue
				}
				fact(row, key, privateIdentity(key, id))
				if key != "pool" && !nodeIDs[key+"/"+strings.ToUpper(id)] {
					row.Missing[key+"_node"] = evidence.Partial
				}
			}
			if len(row.Values) < 3 {
				row.Reason = evidence.Malformed
			}
			rows = append(rows, row)
		}
	}
	return rows, err
}

func optionalMetric[T uint16 | uint32 | uint64 | bool](row evidence.DiagnosticRow, field string, v *T) {
	if v != nil {
		fact(row, field, *v)
	} else {
		row.Missing[field] = evidence.Unknown
	}
}

func storageObjectKey(reference string) string {
	for i := 0; i+11 < len(reference); i++ {
		if !strings.EqualFold(reference[i:i+10], `ObjectId="`) {
			continue
		}
		key := reference[i+10:]
		if !strings.HasSuffix(key, `"`) {
			return ""
		}
		key = key[:len(key)-1]
		return strings.NewReplacer(`\\`, `\`, `\"`, `"`).Replace(key)
	}
	return ""
}
