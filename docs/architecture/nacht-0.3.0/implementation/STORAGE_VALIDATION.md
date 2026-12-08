# Storage validation

PV17 enumerates volume GUIDs and present disk interfaces. Each extent retains its disk number, starting offset and length in bytes. Disk interface records carry the disk number and the same process-local PnP pseudonym used by PV10. Filesystem details use the native volume GUID. The TUI resolves drive-letter mounts from the native mount table. Directory mounts remain visible in the ordinary volume view.

The collector opens read-only handles. Windows grants each documented IOCTL independently. It limits each volume to a buffer of 32 extents, enumerates up to 64 volumes and 32 disk interfaces, and uses a two-second I/O deadline per object inside a six-second provider budget. The Registry owns admission and the short-lived collection. Pending I/O is canceled on its own handle and drained before buffers are released.

| ID | Validation | Remaining |
|---|---|---|
| R012 | Live volume, extent and disk rows, NVMe Identify/health on one controller and SATA descriptors. Fixtures verify disjoint multi-disk extents, malformed lengths, restricted/unsupported queries and the maximum unsigned 128-bit counter. | USB and RAID bridges and a live multi-extent disk set. |
| R013 | Live native filesystem identification. The current standard token received access denied for the read handle required by the NTFS dirty-flag query. The Storage namespace opened and exposed no concrete pools to the current token. Fixture checks WMI reference decoding. | Live Storage Spaces topology and associations, shared pools, ReFS, known dirty NTFS and locked BitLocker volumes. |

The NTFS dirty flag is a filesystem state signal. ReFS and other filesystem types retain the reported type and an unsupported result for that specific flag. Storage Spaces uses provider object references for pool-to-virtual, pool-to-physical and virtual-to-physical edges. NVMe counters retain their native units, including rounded 1,000 × 512-byte data units. A controller or bridge that hides SMART data receives a typed missing field.

- [NTFS dirty flag](https://learn.microsoft.com/en-us/windows-hardware/drivers/ifs/fsctl-is-volume-dirty)
- [NVMe storage property queries](https://learn.microsoft.com/en-us/windows/win32/fileio/working-with-nvme-devices)
- [NVMe health data and units](https://learn.microsoft.com/en-us/windows/win32/api/nvme/ns-nvme-nvme_health_info_log)
