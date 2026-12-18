package whoami

import "github.com/pdeslaur/hl/schema"

// #Extension extends a service with its whoami field.
#Extension: {
	// Runs traefik/whoami beside the service's app, the container whoami,
	// listening on 127.0.0.1:<port>. It answers every request with the
	// request it received, which helps when debugging a proxy in front of
	// the app.
	whoami?: #Whoami
}

#Whoami: {
	port: *8081 | int & >0 & <65536
	// The sidecar's image.
	image: *"docker.io/traefik/whoami:v1" | schema.#Image

	// Lists the container with the service's own, such as on hl's dashboard.
	#exports: schema.#Exports & {containers: whoami: {"image": image, autoUpdate: "registry"}}
}
