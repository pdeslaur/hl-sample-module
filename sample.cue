// Package sample bundles this module's service extensions for a spec to pass
// to hl.#Lab.
package sample

import "github.com/pdeslaur/hl-sample-module/modules/whoami"

// #Extensions adds the whoami service field to hl.#Lab:
//
//	hl.#Lab & {#Extensions: sample.#Extensions, #ExtraFacetFields: sample.#FacetFields}
#Extensions: {
	whoami.#Extension
}

// #FacetFields are the fields of #Extensions whose options export to the lab
// (schema.#Exports), such as the containers they add. hl.#Lab looks into
// them once a spec passes them as #ExtraFacetFields.
#FacetFields: ["whoami"]
