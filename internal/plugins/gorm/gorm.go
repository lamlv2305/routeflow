// Package gorm marks GORM query methods as database I/O (gorm.io/gorm).
package gorm

import "routeflow/internal/rules"

var Plugin = rules.Plugin{
	Name: "gorm.io/gorm", Tested: true,
	Sinks: []rules.Sink{
		{Prefix: "gorm.io/gorm", Kind: "db", System: "GORM", Recv: []string{"DB"},
			Methods: []string{"Find", "First", "Last", "Take", "Create", "Save", "Update", "Updates", "Delete", "Exec", "Raw", "Count", "Pluck", "FirstOrCreate", "FirstOrInit"}},
	},
}
