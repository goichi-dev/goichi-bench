// Package ent is the client ent generates for the patients table.
//
// ent v0.14.6 pins a golang.org/x/tools too old for Go 1.27: to generate again
// there, build its command in a module that requires a newer one.
package ent

//go:generate go run entgo.io/ent/cmd/ent@v0.14.6 generate ./schema
