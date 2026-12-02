// Package errgroup is a minimal stand-in used by routeflow tests.
package errgroup

type Group struct{}

func (g *Group) Go(f func() error) {}
func (g *Group) Wait() error       { return nil }
