# Lunara

A modern local development environment for your terminal.

> **Status:** early development (`2.0.0-dev`). Lunara can install Node.js,
> PHP and Caddy, and run PHP and Caddy as services. Other runtimes are not supported yet.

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
| `lunara runtime install php` | Install PHP |
| `lunara runtime list` | List runtimes and their installed versions |
| `lunara start caddy` | Start Caddy in the background on port 80 |
| `lunara start php` | Start PHP-FPM in the background |
| `lunara stop <service>` | Stop a service |
| `lunara restart <service>` | Restart a service |
| `lunara status` | Show which services are running |
| `lunara project add <name> <port>` | Open the application on this port at `http://<name>.localhost` |
| `lunara project add <name> <folder>` | Open the PHP or static website in this folder at `http://<name>.localhost` |
| `lunara project remove <name>` | Remove a project |
| `lunara project list` | List projects |
| `lunara env` | Print shell code that adds runtimes to PATH |

## Using installed runtimes

Add this line to `~/.zshrc` or `~/.bashrc`, then open a new terminal:

```sh
eval "$(lunara env)"
```

## Projects

Start your application, for example on port 3000, then run:

```sh
lunara start caddy
lunara project add blog 3000
```

For a PHP website, use its folder:

```sh
lunara start php
lunara project add shop ~/Sites/shop
```

If the folder has `public/index.php`, as in Laravel, Lunara shows `public`.
Change the PHP settings in `.lunara/services/php/php.ini`, then run
`lunara restart php`.

Open `http://blog.localhost` or `http://shop.localhost` in your browser. Only your own computer can open
it.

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
- [x] Start and stop services
- [x] Local proxy with Caddy
- [x] Project management

## Development

```sh
go test ./...
go vet ./...
go fmt ./...
```

## License

[MIT](LICENSE)