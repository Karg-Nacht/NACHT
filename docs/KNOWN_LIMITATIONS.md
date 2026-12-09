# NACHT 0.4.0 known limitations

| Area | Status | Limit |
|---|---|---|
| Windows host coverage | VERIFIED, one host | Windows 11 Pro x64 build 26200, standard token, one physical RTX 5050. Real hybrid adapters, hot unplug/replug, and other Windows builds need qualification. |
| AMD and Intel | PARTIAL | Windows DXGI/WDDM fallbacks are implemented. The source has no ADLX/IGCL provider and neither vendor runtime was observed on this host. |
| CPU | PARTIAL | Logical activity and reported clocks are available. Reliable effective clocks, package power, attributed package temperature and throttle state depend on suitable interfaces and may be absent. |
| Storage | PARTIAL | NVMe health depends on the driver and device. ATA/SATA uses the reported failure-prediction flag. The vendor block has no common interpretation. USB bridges, RAID and virtual devices can hide health fields. Unavailable evidence has its own status. |
| Network, security and software | PARTIAL | Collection is local and bounded. Restricted objects, inaccessible histories, unsupported signatures and incomplete package declarations reduce coverage. Offline signature verification uses locally available trust data. |
| Windows desktop | PARTIAL | Windows Terminal launched the executable maximized and full-screen. Automated ConPTY interaction and resize passed. Pixel-level inspection of those desktop modes remains open. |
| Windows Installer | PARTIAL | Fresh install, RC1 upgrade, downgrade rejection, PATH restoration and user-data retention passed on a disposable Windows Server runner. The desktop UAC prompt and upgrade from the archived 0.2.0 MSI remain unverified. |
| Race detector | VERIFIED | The Windows suite passed locally with CGO and LLVM-MinGW. Instrumentation and host coverage bound this result. |
| Windows artifacts | VERIFIED unsigned | Portable and MSI packages carry no Authenticode signature. Match downloads against the SHA-256 manifest. |

### Windows Terminal manual procedure

1. Start the portable executable in Windows Terminal with a Unicode-capable font. At 80×24, inspect Overview, Hardware and Intelligence. Use Tab, arrow keys, Enter, Esc and `?` to verify focus and help.
2. Maximize the window, enter full-screen with its configured shortcut, and resize through 100×30, 120×40, 160×50 and 200×60 where the display allows. Resize with a detail panel open and return to it.
3. In Hardware, open the longest device name and inspect provider coverage. On a suitable hybrid or multi-GPU machine, compare each displayed device identity and available metrics. Check square graphs for alignment and gaps.
4. Run Quick and Intelligence, cancel a scan with Ctrl+C, and confirm completed evidence can be viewed. Quit with `q`.
