// Package motd is a host module, from outside hl, that writes /etc/motd.
package motd

import (
	"fmt"
	"strings"

	"github.com/pdeslaur/hl/bundle"
	"github.com/pdeslaur/hl/modules"
)

func init() {
	modules.Register("sample.motd", func() any { return new(MOTD) })
}

// MOTD mirrors #MOTD in motd.cue.
type MOTD struct {
	Banner string `json:"banner"`
}

// Render writes /etc/motd with the configured banner and host name.
func (m *MOTD) Render(h modules.Host, b *modules.Builder) error {
	text := strings.TrimRight(m.Banner, "\n")
	content := fmt.Sprintf("%s (%s)\n", text, h.Name)
	b.File(bundle.File{
		Path:  "/etc/motd",
		Owner: modules.RootOwner,
		Mode:  0o644,
		Parts: []bundle.Part{bundle.Text(content)},
	})
	return nil
}
