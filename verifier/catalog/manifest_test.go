package catalog

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/Animus-OSC/argus-open/verifier/seal"
)

func TestInventory(t *testing.T) {
	m, err := Inventory()
	if err != nil || m.Version != ManifestVersion || len(m.Profiles) != 22 || !digestPattern.MatchString(m.Digest) {
		t.Fatalf("incomplete manifest: %v", err)
	}
	var checks int
	var total Coverage
	last := ""
	for _, x := range m.Profiles {
		p, raw, err := Get(x.ID)
		if err != nil || x.Revision != seal.Digest(raw) || x.ID <= last || x.Commit != p.Commit {
			t.Fatalf("%s: %v", x.ID, err)
		}
		if x.Script != "" && m.Files["scripts/"+x.Script] != x.ScriptDigest {
			t.Fatalf("missing script %s", x.Script)
		}
		checks += x.Checks
		total.Headlines += x.Coverage.Headlines
		total.ByCheck += x.Coverage.ByCheck
		total.ByRecord += x.Coverage.ByRecord
		total.Unformalized += x.Coverage.Unformalized
		last = x.ID
		raw[0] = '!'
		p.Claims[0].Headline = !p.Claims[0].Headline
		p.Trees[p.Folder] = "changed"
		if len(p.Runner.Tools) > 0 {
			p.Runner.Tools[0] = "unknown"
		}
		if Known(x.ID, raw) {
			t.Fatal("changed bytes recognized")
		}
	}
	if checks != 186 || total != (Coverage{Headlines: 59, ByCheck: 34, ByRecord: 24, Unformalized: 1}) {
		t.Fatalf("%d checks, %+v", checks, total)
	}
	again, err := Inventory()
	if err != nil || !reflect.DeepEqual(m, again) {
		t.Fatal("a caller altered the embedded catalog")
	}
}

func TestDigestBindsNamesAndBytes(t *testing.T) {
	fixture := fstest.MapFS{"profiles/a.json": {Data: []byte("{}")}, "scripts/b": {Data: []byte("sample")}}
	_, first, err := inventoryDigest(fixture)
	if err != nil {
		t.Fatal(err)
	}
	fixture["profiles/a.json"].Data = append(fixture["profiles/a.json"].Data, ' ')
	_, second, err := inventoryDigest(fixture)
	if err != nil || first == second {
		t.Fatal("ignored raw byte change")
	}
	fixture["scripts/c"] = fixture["scripts/b"]
	delete(fixture, "scripts/b")
	_, third, err := inventoryDigest(fixture)
	if err != nil || second == third {
		t.Fatal("ignored path change")
	}
}
