package types

import (
	"reflect"
	"testing"
)

func testInterner() func(string) *string {
	pool := map[string]*string{}
	return func(s string) *string {
		if p := pool[s]; p != nil {
			return p
		}
		p := new(string)
		*p = s
		pool[s] = p
		return p
	}
}
func TestPublicTypeNamesPreserveIdentity(t *testing.T) {
	intern := testInterner()
	typ := NewInterfaceType("coretypes.Error", (*Error)(nil), nil)
	registry := Registry{intern("coretypes.Error"): typ}
	entries := []PublicTypeName{{Name: "Error", Type: typ, Aliases: []string{"coretypes.Error"}}}
	beforeHash := typ.Hash()
	if err := registry.InstallPublicNames(entries, intern); err != nil {
		t.Fatal(err)
	}
	if typ.Name != "Error" || registry.Lookup(intern("Error")) != typ || registry.Lookup(intern("coretypes.Error")) != typ {
		t.Fatal("name/identity lost")
	}
	if typ.Hash() != beforeHash {
		t.Fatal("first installation changed hash")
	}
	hash := typ.Hash()
	if err := registry.InstallPublicNames(entries, intern); err != nil {
		t.Fatal(err)
	}
	if typ.Hash() != hash {
		t.Fatal("identity hash changed")
	}
	if !typ.ReflectType.Implements(reflect.TypeOf((*Error)(nil)).Elem()) {
		t.Fatal("reflection changed")
	}
}
func TestPublicTypeNamesRejectCollisionsAtomically(t *testing.T) {
	intern := testInterner()
	a := NewValueType("coretypes.Int", (*Int)(nil), nil)
	b := NewValueType("Double", (*Double)(nil), nil)
	registry := Registry{intern("Int"): b}
	if err := registry.InstallPublicNames([]PublicTypeName{{"Int", a, nil}}, intern); err == nil {
		t.Fatal("existing collision accepted")
	}
	if a.Name != "coretypes.Int" || len(registry) != 1 {
		t.Fatal("partial mutation")
	}
	registry = Registry{}
	if err := registry.InstallPublicNames([]PublicTypeName{{"Int", a, []string{"legacy"}}, {"Double", b, []string{"legacy"}}}, intern); err == nil {
		t.Fatal("planned collision accepted")
	}
	if len(registry) != 0 || a.Name != "coretypes.Int" {
		t.Fatal("partial mutation")
	}
	if err := registry.InstallPublicNames([]PublicTypeName{{Name: "Unknown"}}, intern); err == nil {
		t.Fatal("nil type")
	}
}

func TestPublicTypeNamesRejectConflictingCanonicalNames(t *testing.T) {
	intern := testInterner()
	a := NewValueType("coretypes.Int", (*Int)(nil), nil)
	r := Registry{}
	if err := r.InstallPublicNames([]PublicTypeName{{"Int", a, nil}, {"OtherInt", a, nil}}, intern); err == nil {
		t.Fatal("same pointer with conflicting canonical names")
	}
	if len(r) != 0 || a.Name != "coretypes.Int" {
		t.Fatal("partial mutation")
	}
}
