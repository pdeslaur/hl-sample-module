// Package sample embeds this module's CUE and registers it with hl, so a
// custom hl binary serves github.com/pdeslaur/hl-sample-module@v0 to specs
// without a CUE registry.
package sample

import (
	"embed"

	"github.com/pdeslaur/hl"
)

// CUE is the CUE module github.com/pdeslaur/hl-sample-module@v0.
//
//go:embed cue.mod/module.cue *.cue modules/*/*.cue
var CUE embed.FS

func init() {
	hl.RegisterCUE(CUE)
}
