package three

import "encoding/json"

// importMap tells the browser where the scene script's imports, "three"
// and "three/addons/", are loaded from, for a release.
type importMap struct {
	Imports map[string]string `json:"imports"`
}

// importMapFor writes the import map of a three.js release as JSON.
func importMapFor(release string) string {
	base := cdnUrl + release
	data, err := json.Marshal(importMap{Imports: map[string]string{
		"three":         base + "/build/three.module.min.js",
		"three/addons/": base + "/examples/jsm/",
	}})
	if err != nil {
		panic("gomix three: " + err.Error())
	}
	return string(data)
}
