//go:build linux || darwin

package icon

import (
	_ "embed"
)

//go:embed icon90.png
var Data []byte
