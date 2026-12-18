// Package whoami extends a service with a whoami field, running
// traefik/whoami as a sidecar in the service's pod.
package whoami

import (
	"fmt"
	"strconv"

	"github.com/pdeslaur/hl/modules"
	"github.com/pdeslaur/hl/pod"
)

func init() {
	modules.Register("service.whoami", func() any { return new(Whoami) })
}

// Whoami mirrors #Whoami, a service's whoami field.
type Whoami struct {
	Port  int    `json:"port"`
	Image string `json:"image"`
}

// Extend adds the sidecar, the container whoami, named <service>-whoami.
func (w *Whoami) Extend(s modules.Service, p *pod.Pod, _ *modules.Builder) error {
	name := s.Name + "-whoami"
	if p.Container(name) != nil {
		return fmt.Errorf("container whoami has the name of the whoami sidecar")
	}
	p.Add(&pod.Container{
		Name:       name,
		Image:      w.Image,
		AutoUpdate: "registry",
		Environment: []string{
			"WHOAMI_PORT_NUMBER=" + strconv.Itoa(w.Port),
			"WHOAMI_NAME=" + s.Name,
		},
		DropCapability:  []string{"ALL"},
		NoNewPrivileges: true,
	})
	return nil
}
