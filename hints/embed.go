// Package hints holds the row files compiled into throwline.
//
// Each hints/<tool>.hints file holds the rows for one tool. The format is described by the
// row package; throwline lint checks it and throwline replay proves each row on the real tool.
package hints

import "embed"

// Files holds every *.hints file in this folder.
//
//go:embed *.hints
var Files embed.FS
