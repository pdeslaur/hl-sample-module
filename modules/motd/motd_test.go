package motd

import (
	"testing"

	"github.com/pdeslaur/hl/bundle"
	"github.com/pdeslaur/hl/modules"
)

func TestRender(t *testing.T) {
	var bnd bundle.Bundle
	b := modules.NewBuilder(&bnd, "motd", map[string]string{})
	m := &MOTD{Banner: "Welcome to the homelab"}
	if err := m.Render(modules.Host{Name: "pi01"}, b); err != nil {
		t.Fatal(err)
	}
	if len(bnd.Files) != 1 {
		t.Fatalf("files = %d, want 1", len(bnd.Files))
	}
	f := bnd.Files[0]
	if f.Path != "/etc/motd" || f.Owner != modules.RootOwner || f.Mode != 0o644 {
		t.Errorf("file = %+v", f)
	}
	if len(f.Parts) != 1 || f.Parts[0].Text != "Welcome to the homelab (pi01)\n" {
		t.Errorf("parts = %+v", f.Parts)
	}
}
