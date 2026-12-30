package platform

import "testing"

func TestPathsReturnErrorWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")

	paths := map[string]func() (string, error){
		"LunaraHome": LunaraHome,
		"ConfigPath": ConfigPath,
		"BinDir":     BinDir,
		"RuntimeDir": RuntimeDir,
		"ServiceDir": ServiceDir,
		"ProjectDir": ProjectDir,
		"LogDir":     LogDir,
		"CacheDir":   CacheDir,
	}

	for name, path := range paths {
		t.Run(name, func(t *testing.T) {
			if got, err := path(); err == nil {
				t.Errorf("expected an error, got path %q", got)
			}
		})
	}
}
