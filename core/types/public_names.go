package types

import "fmt"

// PublicTypeName is an explicit language API entry, not a Go-package prefix rule.
// Qualified spellings already exposed by extracted runtimes remain aliases.
type PublicTypeName struct {
	Name    string
	Type    *Type
	Aliases []string
}

// PublicTypeNames covers the existing bootstrap TYPE table. Do not expose new
// implementation types merely because they live in a particular Go package.
func PublicTypeNames(t *Types) []PublicTypeName {
	return []PublicTypeName{
		{"Associative", t.Associative, []string{"coretypes.Associative"}},
		{"Callable", t.Callable, []string{"coretypes.Callable"}},
		{"Collection", t.Collection, []string{"coretypes.Collection"}},
		{"Comparable", t.Comparable, []string{"coretypes.Comparable"}},
		{"Comparator", t.Comparator, []string{"coretypes.Comparator"}},
		{"Counted", t.Counted, []string{"coretypes.Counted"}},
		{"CountedIndexed", t.CountedIndexed, []string{"coretypes.CountedIndexed"}},
		{"Deref", t.Deref, []string{"coretypes.Deref"}},
		{"Channel", t.Channel, nil},
		{"Error", t.Error, []string{"coretypes.Error"}},
		{"Gettable", t.Gettable, []string{"coretypes.Gettable"}},
		{"Indexed", t.Indexed, []string{"coretypes.Indexed"}},
		{"IOReader", t.IOReader, nil}, {"IOWriter", t.IOWriter, nil},
		{"KVReduce", t.KVReduce, []string{"coretypes.KVReduce"}},
		{"Reduce", t.Reduce, []string{"coretypes.Reduce"}},
		{"Map", t.Map, []string{"coretypes.Map"}},
		{"Meta", t.Meta, []string{"coretypes.Meta"}},
		{"Named", t.Named, []string{"coretypes.Named"}},
		{"Number", t.Number, []string{"coretypes.Number"}},
		{"Pending", t.Pending, []string{"coretypes.Pending"}},
		{"Ref", t.Ref, []string{"coretypes.Ref"}},
		{"Reversible", t.Reversible, []string{"coretypes.Reversible"}},
		{"Seq", t.Seq, []string{"coretypes.Seq"}},
		{"Seqable", t.Seqable, []string{"coretypes.Seqable"}},
		{"Sequential", t.Sequential, []string{"coretypes.Sequential"}},
		{"Set", t.Set, []string{"coretypes.Set"}},
		{"Stack", t.Stack, []string{"coretypes.Stack"}},
		{"ArrayMap", t.ArrayMap, []string{"corecollections.ArrayMap"}},
		{"ArrayMapSeq", t.ArrayMapSeq, []string{"corecollections.ArrayMapSeq"}},
		{"ArrayNodeSeq", t.ArrayNodeSeq, []string{"corecollections.ArrayNodeSeq"}},
		{"ArraySeq", t.ArraySeq, []string{"corecollections.ArraySeq"}},
		{"MapSet", t.MapSet, []string{"corecollections.MapSet"}},
		{"Atom", t.Atom, nil},
		{"BigFloat", t.BigFloat, []string{"coretypes.BigFloat"}},
		{"BigInt", t.BigInt, []string{"coretypes.BigInt"}},
		{"Boolean", t.Boolean, []string{"coretypes.Boolean"}},
		{"Time", t.Time, []string{"coretypes.Time"}},
		{"Buffer", t.Buffer, nil},
		{"Char", t.Char, []string{"coretypes.Char"}},
		{"ConsSeq", t.ConsSeq, []string{"corecollections.ConsSeq"}},
		{"Delay", t.Delay, []string{"coretypes.Delay"}},
		{"Double", t.Double, []string{"coretypes.Double"}},
		{"EvalError", t.EvalError, nil}, {"ExInfo", t.ExInfo, nil}, {"Fn", t.Fn, nil},
		{"File", t.File, nil}, {"BufferedReader", t.BufferedReader, nil},
		{"HashMap", t.HashMap, []string{"corecollections.HashMap"}},
		{"Int", t.Int, []string{"coretypes.Int"}},
		{"Keyword", t.Keyword, []string{"coretypes.Keyword"}},
		{"LazySeq", t.LazySeq, []string{"corecollections.LazySeq"}},
		{"List", t.List, []string{"corecollections.List"}},
		{"MappingSeq", t.MappingSeq, []string{"corecollections.MappingSeq"}},
		{"Namespace", t.Namespace, nil}, {"Nil", t.Nil, nil},
		{"NodeSeq", t.NodeSeq, []string{"corecollections.NodeSeq"}},
		{"ParseError", t.ParseError, nil}, {"Proc", t.Proc, nil},
		{"Ratio", t.Ratio, []string{"coretypes.Ratio"}},
		{"RecurBindings", t.RecurBindings, []string{"coretypes.RecurBindings"}},
		{"Regex", t.Regex, []string{"coretypes.Regex"}},
		{"String", t.String, []string{"coretypes.String"}},
		{"Symbol", t.Symbol, []string{"coretypes.Symbol"}},
		{"Type", t.Type, []string{"coretypes.Type"}},
		{"Var", t.Var, nil},
		{"Vector", t.Vector, []string{"corecollections.Vector"}},
		{"Vec", t.Vec, []string{"coretypes.Vec"}},
		{"ArrayVector", t.ArrayVector, []string{"corecollections.ArrayVector"}},
		{"VectorRSeq", t.VectorRSeq, []string{"corecollections.VectorRSeq"}},
		{"VectorSeq", t.VectorSeq, []string{"corecollections.VectorSeq"}},
		{"StringSeq", t.StringSeq, []string{"corestr.StringSeq"}},
	}
}

// InstallPublicNames validates every spelling before changing the registry.
// Call during bootstrap, before concurrent reads. Existing Type identities and
// reflection contracts are preserved; metadata is updated by the owning runtime.
func (r Registry) InstallPublicNames(entries []PublicTypeName, intern func(string) *string) error {
	planned := make(map[string]*Type)
	canonical := make(map[*Type]string)
	for _, entry := range entries {
		if entry.Type == nil {
			return fmt.Errorf("public type %s is nil", entry.Name)
		}
		if old, ok := canonical[entry.Type]; ok && old != entry.Name {
			return fmt.Errorf("conflicting canonical type names: %s and %s", old, entry.Name)
		}
		canonical[entry.Type] = entry.Name
		names := append([]string{entry.Name, entry.Type.Name}, entry.Aliases...)
		for _, name := range names {
			if name == "" {
				return fmt.Errorf("empty public type name")
			}
			if old, ok := planned[name]; ok && old != entry.Type {
				return fmt.Errorf("public type name collision: %s", name)
			}
			if old := r.Lookup(intern(name)); old != nil && old != entry.Type {
				return fmt.Errorf("existing type name collision: %s", name)
			}
			planned[name] = entry.Type
		}
	}
	for name, typ := range planned {
		r.Register(intern(name), typ)
	}
	for _, entry := range entries {
		entry.Type.Name = entry.Name
	}
	return nil
}
