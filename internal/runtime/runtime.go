package runtime

type Runtime struct {
	Name        string
	Version     string
	Description string
}

func New(name, version, description string) Runtime {
	return Runtime{
		Name:        name,
		Version:     version,
		Description: description,
	}
}
