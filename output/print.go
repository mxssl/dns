// Package output renders API responses.
package output

import (
	"bytes"
	"fmt"
	"io"

	"github.com/tidwall/pretty"
)

// Print writes the JSON document b to w, colorized unless raw is set.
func Print(w io.Writer, b []byte, raw bool) error {
	if !raw {
		b = pretty.Color(b, nil)
	}
	_, err := fmt.Fprintln(w, string(bytes.TrimSpace(b)))
	return err
}
