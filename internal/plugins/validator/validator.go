// Package validator marks go-playground/validator calls as request input checks.
package validator

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "github.com/go-playground/validator", Tested: false,
	Inputs: []string{"github.com/go-playground/validator"},
}
