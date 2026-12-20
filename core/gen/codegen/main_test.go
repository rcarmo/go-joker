//go:build gen_code
// +build gen_code

package main

import (
	"reflect"
	"testing"

	core "github.com/rcarmo/go-joker/v42/core"
	corert "github.com/rcarmo/go-joker/v42/core/runtime"
	types "github.com/rcarmo/go-joker/v42/core/types"
	collections "github.com/rcarmo/go-joker/v42/core/types/collections"
	corestr "github.com/rcarmo/go-joker/v42/core/types/string"
)

func TestCoreTypeStringMapsMovedTypes(t *testing.T) {
	env := &GenEnv{StaticImport: NewImports()}
	for typ, want := range map[reflect.Type]string{
		reflect.TypeFor[corestr.Pool]():                   "corestr.Pool",
		reflect.TypeFor[map[string]*string]():            "map[string]*string",
		reflect.TypeFor[[]*corert.Atom]():                 "[]*corert.Atom",
		reflect.TypeFor[*corert.ObjectChannel]():          "*corert.ObjectChannel",
		reflect.TypeFor[*collections.ArrayMap]():          "*corecollections.ArrayMap",
		reflect.TypeFor[[]collections.PersistentVector](): "[]corecollections.PersistentVector",
		reflect.TypeFor[map[*string]*types.Type]():        "map[*string]*coretypes.Type",
		reflect.TypeFor[[]core.Expr]():                    "[]Expr",
	} {
		if got := env.typeString(typ); got != want {
			t.Fatalf("typeString(%s) = %q, want %q", typ, got, want)
		}
	}
}

func TestBootstrapNativeVarMetadata(t *testing.T) {
	for _, name := range []string{"list__", "cons__"} {
		vr := core.GLOBAL_ENV.CoreNamespace.Resolve(name)
		if vr == nil || vr.GetMeta() == nil {
			t.Fatalf("missing bootstrap metadata for %s", name)
		}
		ok, got := vr.GetMeta().Get(types.MakeKeyword(core.STRINGS.Intern, "name"))
		if !ok || !got.Equals(types.MakeSymbol(core.STRINGS.Intern, name)) {
			t.Fatalf("metadata name for %s: %v", name, got)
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
