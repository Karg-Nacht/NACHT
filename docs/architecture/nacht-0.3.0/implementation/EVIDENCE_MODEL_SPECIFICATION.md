# Evidence model

The independent `nacht.intelligence-evidence.v1` graph belongs to exactly one scan ID. `nacht.intelligence.v1` reports reference the graph digest. Existing scan JSON and the `nacht.evidence.v1` manifest, coverage and Windows sidecar remain readable through the existing commands.

An observation has a versioned envelope, stable scan-local ID, provider ID and underlying source family, scope, entity, field, unit, typed value, event or sample time, collection time, window, status, freshness, missing reason, provenance, source reliability and sensitivity. Unsigned counters retain their full integer range. A missing value is omitted. Exact supported zero remains zero.

Native Windows process identity uses the boot GUID, PID and exact creation time. File identity comes from the inspected handle and is keyed before retention. Device identities follow collector scope. A DXGI adapter uses its LUID within the observed boot. A service uses the SCM name. A scheduled action uses its full registered task path and action index. Network attribution uses the existing IP Helper bracketing. The graph records storage extents, package relationships, configured executable relations and unresolved references. A sampled WDDM engine row can identify its DXGI adapter within the scan. A PID in the engine name supplies no process binding.

Freshness requires collection inside the analyzed scan. Historical events can remain admissible inside the declared Event Log query window. Underlying-source aliases deduplicate identical facts. Independent measurements at different times or scopes survive. Overlapping, scoped values on the same exact entity can produce conflicts. The interval sweep emits a bounded set of disagreeing pairs, with both observation IDs.

Confidence levels are heuristic. Insufficient means a required witness is unavailable, denied, stale or absent. Low means the available support is materially conflicting or its identity is unresolved. Moderate means exact current evidence supports the bounded claim. High also requires at least two direct, independent source families. The evaluation retains the supporting, contradicting, stale, denied and missing input references. Confidence is scoped to the claim.

The graph accepts at most 8,192 candidate facts and 2,048 candidate edges. It retains at most 4,096 observations and 1,024 edges and counts omissions. Evidence projection prioritizes conclusion-bearing fields. Deduplication and indexing are linear in the bounded input and the reporting order and conflict sweep are O(n log n).
