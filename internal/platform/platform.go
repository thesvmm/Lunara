package platform

import "runtime"

type Info struct {
	OS           string
	Architecture string
}

func Detect() Info {
	return Info{
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
	}
}
