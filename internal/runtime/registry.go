package runtime

type Registry struct {
	runtimes []Runtime
}

func NewRegistry() *Registry {
	return &Registry{
		runtimes: []Runtime{
			New("php", "8.4", "PHP runtime"),
			New("node", "22", "Node.js runtime"),
			New("mysql", "8.4", "MySQL database"),
			New("postgresql", "17", "PostgreSQL database"),
			New("caddy", "2", "Caddy web server"),
		},
	}
}

func (r *Registry) List() []Runtime {
	return r.runtimes
}

func (r *Registry) Find(name string) []Runtime {
	var results []Runtime

	for _, runtime := range r.runtimes {
		if runtime.Name == name {
			results = append(results, runtime)
		}
	}

	return results
}
