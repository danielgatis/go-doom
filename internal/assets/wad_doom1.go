//go:build doom1

package assets

import _ "embed"

var WADName = "doom1.wad"

//go:embed embed/wads/doom1.wad
var WADData []byte
