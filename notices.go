// Package notices embeds the license texts into portable binaries.
package notices

import _ "embed"

//go:embed LICENSE
var License string

//go:embed licenses/Go.txt
var Go string

//go:embed licenses/m1ddc.txt
var M1DDC string

func Text() string {
	return "Deskflow Monitor Switch\nCopyright (c) Deskflow Monitor Switch contributors\nGPL-2.0-only\nSource https://github.com/mouseshuo/deskflow-monitor-switch\n\n" + License + "\n\nGo runtime and standard library\n" + Go + "\n\nm1ddc (macOS arm64 packages)\n" + M1DDC
}
