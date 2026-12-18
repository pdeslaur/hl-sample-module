// Command hl is a custom hl binary: every standard hl module plus this
// module's host module and service extension.
package main

import (
	"github.com/pdeslaur/hl/cli"
	_ "github.com/pdeslaur/hl/modules/standard"

	_ "github.com/pdeslaur/hl-sample-module/standard"
)

func main() { cli.Main() }
