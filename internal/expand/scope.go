package expand

import "routeflow/internal/model"

// Bound is a closure or func bound to a param. Def is the scope where the closure was written.
type Bound struct {
	Func model.FuncID
	Def  *Scope
	Used *bool
}

// Scope is one link of the binding chain. Lookups walk Parent.
type Scope struct {
	Parent *Scope
	Funcs  map[model.ParamRef]Bound
	Ints   map[model.ParamRef]string
}

func (s *Scope) setFunc(r model.ParamRef, b Bound) {
	if s.Funcs == nil {
		s.Funcs = map[model.ParamRef]Bound{}
	}
	s.Funcs[r] = b
}

func (s *Scope) setInt(r model.ParamRef, v string) {
	if s.Ints == nil {
		s.Ints = map[model.ParamRef]string{}
	}
	s.Ints[r] = v
}

// Func returns the func bound to r.
func (s *Scope) Func(r model.ParamRef) (Bound, bool) {
	for ; s != nil; s = s.Parent {
		if b, ok := s.Funcs[r]; ok {
			return b, true
		}
	}
	return Bound{}, false
}

// Int returns the constant bound to r.
func (s *Scope) Int(r model.ParamRef) (string, bool) {
	for ; s != nil; s = s.Parent {
		if v, ok := s.Ints[r]; ok {
			return v, true
		}
	}
	return "", false
}
