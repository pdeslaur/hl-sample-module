package whoami

import (
	"slices"
	"strings"
	"testing"

	"github.com/pdeslaur/hl/bundle"
	"github.com/pdeslaur/hl/modules"
	"github.com/pdeslaur/hl/pod"
)

func extend(t *testing.T, p *pod.Pod) error {
	t.Helper()
	b := modules.NewBuilder(&bundle.Bundle{}, "svc", map[string]string{})
	return (&Whoami{Port: 8081, Image: "x.io/whoami"}).Extend(modules.Service{Name: "svc"}, p, b)
}

func TestExtend(t *testing.T) {
	p := &pod.Pod{Name: "svc"}
	if err := extend(t, p); err != nil {
		t.Fatal(err)
	}
	c := p.Container("svc-whoami")
	if c == nil {
		t.Fatal("no svc-whoami container")
	}
	if c.Image != "x.io/whoami" || !slices.Contains(c.Environment, "WHOAMI_PORT_NUMBER=8081") || !slices.Contains(c.Environment, "WHOAMI_NAME=svc") {
		t.Errorf("sidecar = %+v", c)
	}
}

func TestExtendRefusesTakenName(t *testing.T) {
	p := &pod.Pod{Name: "svc"}
	p.Add(&pod.Container{Name: "svc-whoami"})
	if err := extend(t, p); err == nil || !strings.Contains(err.Error(), "has the name of the whoami sidecar") {
		t.Errorf("err = %v", err)
	}
}
