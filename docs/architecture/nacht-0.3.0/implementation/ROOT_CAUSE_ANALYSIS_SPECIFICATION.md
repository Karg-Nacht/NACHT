# Root-cause candidates

The engine reads bounded Event Log evidence from the existing collectors. It uses existing native process, network, storage and device identities when a collected relationship has sufficient attribution. Applications and devices with suggestive labels remain unresolved. Candidate generation indexes exact identity and chronology and retains source observations and explicit alternatives.

| Observed problem | Leading interpretation and diagnostic scope |
|---|---|
| Kernel-Power 41 only | An unexpected restart occurred. Preserve power interruption, protection trip, hardware fault, driver or operating-system failure and unknown cause as alternatives. |
| Kernel-Power 41 with same-record nonzero BugcheckCode | The attached code supports a bugcheck candidate. The trigger remains unknown. Conflicting codes prevent ranking the candidate. |
| WHEA error followed by display recovery with verified adapter and boot | If the hardware observation precedes the recovery by at most two minutes, suggest inspecting the associated GPU, bus and driver. |
| WHEA, display recovery or application failure with incomplete attribution | Show what Windows recorded, missing identity and read-only follow-up. |

Wave 03 live WHEA and display recovery rows can retain a PCI tuple or driver label. They cannot establish a verified event-to-DXGI adapter relationship for the conditional same-adapter rule. That positive path is exercised by synthetic fixtures. Planned transitions and coincident events never establish causality by proximity. Boot and process-generation checks prevent cross-session attribution.

The result includes the incident time, entity, support, contradictory evidence where observed, remaining unknowns, alternatives, confidence, and a read-only next step.
