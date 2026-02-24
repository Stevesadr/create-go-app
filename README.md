# Go Project Scaffolding Tool

A simple CLI tool to scaffold opinionated Go backend projects with a single command.

It creates a ready-to-start folder structure, boilerplate `main.go`, API layout, config files, and Docker Compose setup so you can focus on writing **business logic** instead of repeating setup work.

---

## Features

- Generate a Go backend project with one command:
  - `cmd/main.go` entrypoint
  - `api` folders (handler, middleware, validations, routers, helper)
  - `config` package with base config files
  - `docker/docker-compose.yml` using embedded templates
  - basic `tests`, `services`, `scripts`, `pkg`, `data`, `common`, `constants` folders
- Uses Go `embed` to ship templates inside the binary (no need to copy template files manually).
- Adds `.gitkeep` to empty folders so Git tracks the whole structure.
- Runs `go mod init` for the new project automatically.

---

## Generated Project Structure

When you run `create-go-app my-project`, it generates a structure similar to:

```text
my-project/
├── api/
│   ├── handler/
│   ├── helper/
│   ├── middleware/
│   ├── validations/
│   └── routers/
├── cmd/
│   └── main.go
├── config/
│   ├── config.go
│   └── config-development.yml
├── constants/
├── common/
├── data/
│   ├── db/
│   ├── cache/
│   └── models/
├── docker/
│   └── docker-compose.yml
├── docs/
├── logs/
│   └── log.log
├── pkg/
├── scripts/
├── services/
├── tests/
│   ├── integration/
│   └── unit/
└── go.mod         (created by the tool)
```

## Installation

```bash
go install github.com/Stevesadr/create-go-app@latest
```

## Add Path

```bash
echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.zshrc
source ~/.zshrc
```

## Usage

```bash
# Create new project
create-go-app my-project

# Go inside and run
cd my-project
go run ./cmd/main.go
```

## Templates

Templates are embedded using `go:embed`. Files in `templates/` folder:
```text
templates/
├── docker-compose.yml
├── config/config.go
└── config/config-development.yml
```
Edit templates, then:
```bash
go install .
```

## Development

```bash
git clone https://github.com/stevesadr/go-project-scaffolding-tool.git
cd go-project-scaffolding-tool
go mod tidy
go install .
```

## License

[MIT](https://choosealicense.com/licenses/mit/)