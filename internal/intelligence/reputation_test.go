// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"encoding/json"
	"strings"

	"nacht/internal/scan"
	"nacht/internal/security"
	"testing"
	"time"
)

func TestExecutableProjectionKeepsIdentifyingContextOpaque(t *testing.T) {
	file := security.File{LocalIdentity: "sensitive-volume-serial", SHA256: strings.Repeat("a", 64), Signature: "valid", Publisher: "private-publisher"}
	config := security.Object{ID: "private-registration", Path: `C:\Users\private-account\app.exe`,
		Arguments: "private-argument", Owner: "private-account", Category: "startup",
		Source: "registry", Enabled: new(bool), ExplicitTarget: true, InspectionAt: epoch, File: &file}
	r := scan.Record{ID: "scan", Started: epoch, Completed: epoch.Add(time.Second),
		Checks: []scan.Result{{CheckID: "startup.registry", Data: []security.Object{config}}}}
	g := normalize(r, []byte("fixture-key"), "", func(p *projection) { p.files(r, nil, "") })
	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"sensitive-volume-serial", "private-publisher", "private-registration", "private-account", "private-argument", "app.exe"} {
		if strings.Contains(string(data), value) {
			t.Fatalf("unredacted value %q", value)
		}
	}
	if len(g.Edges) != 1 || len(g.Observations) < 5 {
		t.Fatal(g)
	}
}

func TestLocalReputationSeparatesTrustAndDigest(t *testing.T) {
	key := []byte("test")
	file := Entity{Kind: "file", ID: PrivateID(key, "file", "volume/123"), Quality: "exact"}
	other := Entity{Kind: "file", ID: PrivateID(key, "file", "volume/456"), Quality: "exact"}
	digest := strings.Repeat("a", 64)
	different := strings.Repeat("b", 64)
	var c Catalog
	at := epoch
	run := func(file Entity, digest, signature string, learn bool) Reputation {
		at = at.Add(time.Second)
		id := token(at.String())
		o := fixture("file.sha256", "win32-file-handle", file, Text(digest))
		o.At, o.Collected, o.Window, o.Snapshot = at, at, Window{at, at}, id
		g := NewGraph(id, o.Window, []Observation{o}, nil)
		return c.assess(g, []fileInput{{file: file, owner: host, slot: token("slot"), at: at, digest: digest, signature: signature, publisher: signature == "valid"}}, learn)[0]
	}
	r := run(file, digest, "unsigned", true)
	if r.Signature != "unsigned" || r.ExactMatch || r.Previous != nil || r.KnownPublisher {
		t.Fatal(r)
	}
	r = run(file, digest, "valid", true)
	if !r.KnownPublisher || !r.ExactMatch || !r.PreviouslyObserved {
		t.Fatal(r)
	}
	r = run(other, different, "digest_mismatch", false)
	if r.Change != "file_replaced" || r.ExactMatch || r.PreviouslyObserved || r.Previous.Digest != digest {
		t.Fatal(r)
	}
	r = run(file, different, "unsigned", false)
	if r.Change != "content_changed" || r.Signature != "unsigned" {
		t.Fatal(r)
	}
	r = run(file, "", "unavailable", false)
	if r.Digest != "" || r.Previous != nil || r.ExactMatch {
		t.Fatal(r)
	}
}
