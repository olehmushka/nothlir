// Package api holds the description of the messages. "go generate" makes the Go and the TypeScript types from it.
package api

//go:generate go tool oapi-codegen --config oapi-codegen.yaml openapi.yaml
//go:generate npm --prefix ../web run generate
