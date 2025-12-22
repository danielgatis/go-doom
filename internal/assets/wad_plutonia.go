//go:build plutonia

package assets

import _ "embed"

var WADName = "plutonia.wad"

//go:embed embed/wads/plutonia.wad
var WADData []byte
