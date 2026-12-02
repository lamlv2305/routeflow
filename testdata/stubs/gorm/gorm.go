// Package gorm is a minimal stand-in used by routeflow tests.
package gorm

type DB struct{ Error error }

func (db *DB) Model(value any) *DB                 { return db }
func (db *DB) Where(query any, args ...any) *DB    { return db }
func (db *DB) First(dest any, conds ...any) *DB    { return db }
func (db *DB) Create(value any) *DB                { return db }
func (db *DB) Update(column string, value any) *DB { return db }
func (db *DB) Delete(value any, conds ...any) *DB  { return db }
