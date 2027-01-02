package guide

import _ "embed"

// The security guide's code, shown but not run there: this site is
// static, and its layers wrap a server's requests.
var (
	//go:embed snippets/security_policy.txt
	securityPolicySnippet string
	//go:embed snippets/security_rate_limit.txt
	securityRateLimitSnippet string
	//go:embed snippets/security_rate_headers.txt
	securityRateHeadersSnippet string
	//go:embed snippets/security_compression.txt
	securityCompressionSnippet string
)
