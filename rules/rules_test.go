package rules

import (
	"testing"

	internalrules "github.com/probelabs/ste/internal/rules"
)

// TestPublicCatalogMatchesInternal pins the re-export: same size, same stable
// order, same rule ids as the internal catalog.
//
// Verifies: SW-REQ-008
func TestPublicCatalogMatchesInternal(t *testing.T) {
	pub := Catalog()
	internal := internalrules.Catalog()
	if len(pub) != len(internal) {
		t.Fatalf("public catalog size = %d, internal = %d", len(pub), len(internal))
	}
	for i := range pub {
		if pub[i].ID() != internal[i].ID() {
			t.Fatalf("catalog[%d] = %s, want %s", i, pub[i].ID(), internal[i].ID())
		}
	}
}
