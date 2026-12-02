//go:build tools
// +build tools

// This file pins dependencies used only by the code generators
// (gen.go, gen_mj.go), which are excluded from builds and thus
// invisible to `go mod tidy`.
package jntajis

import (
	_ "github.com/xuri/excelize/v2"
)
