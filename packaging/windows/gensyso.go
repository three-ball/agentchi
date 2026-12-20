//go:build ignore

// gensyso writes rsrc_windows_amd64.syso (icon with resource id 3, which Wails looks for, plus a manifest):
//
//	copy this directory to an empty module, `go get github.com/tc-hib/winres@v0.3.1`, then `go run gensyso.go PATH/rsrc_windows_amd64.syso`
package main

import (
	"os"

	"github.com/tc-hib/winres"
)

func main() {
	rs := winres.ResourceSet{}
	f, err := os.Open("agentchi.ico")
	check(err)
	ico, err := winres.LoadICO(f)
	check(err)
	check(rs.SetIcon(winres.RT_ICON, ico)) // id 3
	m, err := os.ReadFile("agentchi.exe.manifest")
	check(err)
	x, err := winres.AppManifestFromXML(m)
	check(err)
	rs.SetManifest(x)
	out, err := os.Create(os.Args[1])
	check(err)
	defer out.Close()
	check(rs.WriteObject(out, winres.ArchAMD64))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
