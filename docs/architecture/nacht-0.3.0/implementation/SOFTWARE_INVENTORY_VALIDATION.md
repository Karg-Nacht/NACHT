# Software inventory validation

R016 uses MsiEnumProductsExW and MsiGetProductInfoExW on one OS thread for machine, current-user managed and current-user unmanaged contexts. A product/context has one record. Machine Windows Installer registrations use the same product GUID for reconciliation. Current-user registry entries without an authoritative managed/unmanaged flag only support a same-user registration observation. Both technologies remain independent of display-name collisions.

The MSIX source uses the in-box Windows Runtime projection of PackageManager.FindPackagesForUser for the calling identity. It uses a fixed local script with the built-in Windows PowerShell executable as an optional host. The projection preserves full package name, family, version, architecture and framework status. It requires no Appx cmdlets and has no mandatory runtime dependency. NACHT does not iterate other user profiles or call Win32_Product.

Windows runtime returned both MSI and MSIX rows. A deterministic fixture verifies product-code and scope matching and immutable reconciliation data. Additional lab runs should exercise per-user managed deployments, two registrations sharing a product code across contexts, and Windows Runtime package ACL denial.

- [Native Windows Installer enumeration and thread ownership](https://learn.microsoft.com/en-us/windows/win32/api/msi/nf-msi-msienumproductsexw)
- [PackageManager.FindPackagesForUser](https://learn.microsoft.com/en-us/uwp/api/windows.management.deployment.packagemanager.findpackagesforuser)
