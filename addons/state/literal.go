package state

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// literal writes value as a hyperscript literal. JSON is one: numbers,
// strings, true and false, arrays and objects read the same in both.
func literal(value any) string {
	var written bytes.Buffer
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		panic(fmt.Sprintf("gomix: state value %v cannot be written for the page: %v", value, err))
	}
	return string(bytes.TrimRight(written.Bytes(), "\n"))
}
