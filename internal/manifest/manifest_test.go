package manifest

import (
	"testing"
	"time"
)

const checksum = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestPlanSortsValidatedPaths(t *testing.T) {
	got, err := Plan(Snapshot{
		ID: "nightly-1", CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Files: map[string]string{"z/data.db": checksum, "a/config.json": checksum},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Path != "a/config.json" || got[1].Path != "z/data.db" {
		t.Fatalf("unexpected restore plan: %#v", got)
	}
}

func TestPlanRejectsTraversalAndInvalidChecksum(t *testing.T) {
	base := Snapshot{ID: "nightly-1", CreatedAt: time.Now(), Files: map[string]string{"../secret": checksum}}
	if _, err := Plan(base); err == nil {
		t.Fatal("Plan() accepted a traversal path")
	}
	base.Files = map[string]string{"C:/private/data.db": checksum}
	if _, err := Plan(base); err == nil {
		t.Fatal("Plan() accepted a drive-qualified path")
	}
	base.Files = map[string]string{"data.db": "bad"}
	if _, err := Plan(base); err == nil {
		t.Fatal("Plan() accepted an invalid checksum")
	}
}
