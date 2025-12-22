//go:build tnt

package assets

import _ "embed"

var WADName = "tnt.wad"

//go:embed embed/wads/tnt.wad
var WADData []byte
