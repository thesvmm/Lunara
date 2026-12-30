# Lunara

A modern local development environment for your terminal.

> **Status:** early development (`2.0.0-dev`). Lunara can install Node.js and
> Caddy, and run Caddy as a service. Other runtimes are not supported yet.

## Requirements

- Go 1.27 or newer

## Build from source

```sh
git clone https://github.com/thesvmm/Lunara.git
cd Lunara
go build -o bin/ ./cmd/lunara
```

The program is created in the `bin` folder.

## Commands

| Command | Description |
| --- | --- |
| `lunara init` | Create the Lunara folders and configuration |
| `lunara doctor` | Check that the environment is ready |
| `lunara info` | Show system information |
| `lunara config show` | Show the current configuration |
| `lunara config path` | Show the configuration file location |
| `lunara config init` | Create the configuration only |
| `lunara version` | Show the Lunara version |
| `lunara help` | Show the help message |
| `lunara runtime install node` | Install Node.js |
| `lunara runtime install caddy` | Install Caddy |
| `lunara runtime list` | List runtimes and their installed versions |
| `lunara start caddy` | Start Caddy in the background on port 80 |
| `lunara stop caddy` | Stop Caddy |
| `lunara status` | Show which services are running |
| `lunara env` | Print shell code that adds runtimes to PATH |

## Using installed runtimes

Add this line to `~/.zshrc` or `~/.bashrc`, then open a new terminal:

```sh
eval "$(lunara env)"
```

## Configuration

Lunara stores its files in `.lunara` inside your home folder. The configuration
is in `.lunara/config.json`:

```json
{
	"version": 2,
	"proxy": {
		"provider": "caddy"
	}
}
```

Running `lunara init` again keeps your existing configuration.

## Roadmap

- [ ] Install runtimes (PHP, Node.js, MySQL, PostgreSQL, Caddy)
- [ ] Start and stop services
- [ ] Local proxy with Caddy
- [ ] Project management

## Development

```sh
go test ./...
go vet ./...
go fmt ./...
```

## License

[MIT](LICENSE)