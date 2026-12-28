//go:build windows && amd64

package base

import _ "embed"

//go:embed wintun_amd64.dll
var wintunDLL []byte
