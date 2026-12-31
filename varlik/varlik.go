// Package varlik holds the embedded fonts, covers and icons.
package varlik

import "embed"

//go:embed yazi/*.ttf kapak/*.png simge/*.png
var FS embed.FS
