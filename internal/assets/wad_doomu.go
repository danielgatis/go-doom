//go:build doomu

package assets

import _ "embed"

var WADName = "doomu.wad"

//go:embed embed/wads/doomu.wad
var WADData []byte
