// Package standard registers this module's embedded CUE, host modules and
// service extensions. Blank-import it alongside hl/modules/standard in a
// custom hl binary.
package standard

import (
	// Register the embedded CUE module.
	_ "github.com/pdeslaur/hl-sample-module"

	// Host modules.
	_ "github.com/pdeslaur/hl-sample-module/modules/motd"

	// Service extensions.
	_ "github.com/pdeslaur/hl-sample-module/modules/whoami"
)
