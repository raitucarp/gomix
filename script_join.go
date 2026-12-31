package gomix

import (
	"regexp"
	"strings"
)

// strictDirective finds a script that opens in strict mode, after any
// comments.
var strictDirective = regexp.MustCompile(`^(?:\s|//[^\n]*|/\*[\s\S]*?\*/)*["']use strict["']`)

// joinScripts returns the scripts the app writes, as files to load: one
// file of them all, so a page makes one request, except that a script in
// strict mode keeps a file of its own, as joining would make every script
// after it strict. Scripts loaded one after another share one global
// scope, so a joined file runs as the scripts did apart.
func joinScripts(scripts []script) []string {
	var files, joined []string
	flush := func() {
		if len(joined) > 0 {
			files = append(files, strings.Join(joined, "\n;\n"))
			joined = nil
		}
	}
	for _, s := range scripts {
		if s.kind != scriptRaw {
			continue
		}
		if strictDirective.MatchString(s.data) {
			flush()
			files = append(files, s.data)
			continue
		}
		joined = append(joined, s.data)
	}
	flush()
	return files
}
