// Package rules exposes the default rule catalog to hosts that embed the
// engine. The concrete rules live in the internal rules package; hosts need
// only their Rule interfaces to build a Validator, so this package re-exports
// the catalog under the public module path.
package rules

import (
	"github.com/probelabs/ste"
	internalrules "github.com/probelabs/ste/internal/rules"
)

// Implements: SW-REQ-008

// Catalog returns every rule of the default catalog in stable order. Feed it
// to ste.NewValidator, or filter it first when a host scopes rules per field
// class.
func Catalog() []ste.Rule {
	return internalrules.Catalog()
}
