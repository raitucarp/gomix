package htmx

import "github.com/raitucarp/gomix/element"

// The integrity hashes of the files of Version this package loads. The
// browser refuses a file that does not match, so a release other than
// Version is loaded without them.
const (
	coreIntegrity        = "sha384-6NzMyCdh08UZ4b4M17SJJKQLdDijx4z2IqqKLKD0Q/PzCFQLpFuk3konY0WgqbTy"
	webSocketIntegrity   = "sha384-2tSPS3KRjSfVAfeezL83qT+eILsULmjCHck8f3M58TINQlXkjmyOGSPi6Dp3PT9w"
	eventSourceIntegrity = "sha384-5zdqOOgEI+w1bvDhFjUeS1VYpPKkc1DFc4+WnvUe849JkM4u0s7JSeGpLon7/sRU"
	promptIntegrity      = "sha384-HQ8kNoMwuGC7vR4LyqsO6NKLVyUP5a79Apqq3dnb4zs63bAGF/ePkU31Uw6ncjd6"
)

// script loads the script at address, a file of release, checked against
// integrity when release is Version.
func script(address string, release string, integrity element.IntegrityHash) element.IsHeadElement {
	loaded := element.Script().Src(address)
	if release == Version && integrity != "" {
		loaded.Integrity(integrity).CrossOrigin(element.CrossOriginAnonymous)
	}
	return loaded
}
