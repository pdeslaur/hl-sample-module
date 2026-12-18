package lab

import (
	"github.com/pdeslaur/hl"
	"github.com/pdeslaur/hl-sample-module:sample"
	"github.com/pdeslaur/hl-sample-module/modules/motd"
)

// Checks the whole lab against hl's schema, with this module's service
// extensions added to every service.
hl.#Lab & {
	#Extensions:       sample.#Extensions
	#ExtraFacetFields: sample.#FacetFields
}

hosts: pi: {
	// Raspberry Pi OS: Debian, its network managed by NetworkManager.
	platform: {
		arch:      "arm64"
		stateDir:  "/var/lib/hl"
		init:      "systemd"
		sudo:      true
		packages:  "apt"
		lsm:       "apparmor"
		netconfig: "networkmanager"
	}
	ssh: host: "pi.example.com"
	modules: {
		// The host module from modules/motd.
		// Quoted, so the label does not hide the package motd.
		"motd": motd.#MOTD & {banner: "Welcome to the sample homelab"}
	}
}

services: web: {
	host: "pi"
	uid:  2001
	ports: [8080]
	containers: app: {
		image: "docker.io/library/nginx:alpine"
	}
	// The service extension from modules/whoami: a whoami sidecar on
	// 127.0.0.1:8081, beside nginx.
	whoami: {}
}
