//go:build gen_code
// +build gen_code

package main

import (
	core "github.com/rcarmo/go-joker/v42/core"
	types "github.com/rcarmo/go-joker/v42/core/types"
	"testing"
)

func TestCoreTypeStringMapsMovedRuntimeTypes(t *testing.T) {
	tests := map[string]string{
		"Atom":      "corert.Atom",
		"*Atom":     "*corert.Atom",
		"[]Atom":    "[]corert.Atom",
		"Channel":   "corert.ObjectChannel",
		"*Channel":  "*corert.ObjectChannel",
		"[]Channel": "[]corert.ObjectChannel",
	}
	for input, want := range tests {
		if got := coreTypeString(input); got != want {
			t.Fatalf("coreTypeString(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCoreTypeStringMapsMovedCollectionTypes(t *testing.T) {
	tests := map[string]string{
		"ArrayMap":           "corecollections.ArrayMap",
		"*ArrayMap":          "*corecollections.ArrayMap",
		"[]PersistentVector": "[]corecollections.PersistentVector",
		"*ArrayMapSeq":       "*corecollections.ArrayMapSeq",
		"[]VectorRSeq":       "[]corecollections.VectorRSeq",
		"*StringSeq":         "*StringSeq",
		"*Keyword":           "*coretypes.Keyword",
	}
	for input, want := range tests {
		if got := coreTypeString(input); got != want {
			t.Fatalf("coreTypeString(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPublicTypeGeneratorMetadata(t *testing.T) {
	for _, entry := range types.PublicTypeNames(&core.TYPE) {
		if entry.Type.GetMeta() == nil {
			t.Fatalf("missing generator metadata %s", entry.Name)
		}
		ok, name := entry.Type.GetMeta().Get(types.MakeKeyword(core.STRINGS.Intern, "name"))
		if !ok || name.(types.String).S != entry.Name {
			t.Fatalf("generator public metadata %s: %v", entry.Name, name)
		}
	}
}
