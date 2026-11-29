
# Crossword

A desktop crossword puzzle game focused on the history of Ukraine, built with Go and [Fyne](https://fyne.io/).

<p align="center">
  <img src="assets/preview.png" alt="Application preview" width="900">
</p>

## Features

- Random crossword generation using a built-in Ukrainian history vocabulary
- Interactive crossword grid
- Horizontal and vertical navigation
- Keyboard controls and direction switching
- QWERTY-to-Ukrainian keyboard mapping
- Answer checking with incorrect-cell highlighting
- Single-letter hints
- Full answer reveal
- Elapsed-time tracking
- New puzzle generation

## Tech stack

- Go 1.26.5
- Fyne v2.8.1

## Requirements

- Go 1.26.5 or a compatible newer version
- A C compiler
- Platform-specific dependencies required by Fyne

See the [Fyne installation guide](https://docs.fyne.io/started/) for setup instructions.

## Run locally

Clone the repository and run:

```bash
go mod download
go run .
```

## Build

To build the application for Windows x64:

```powershell
New-Item -ItemType Directory -Force .\dist
go build -ldflags="-H=windowsgui" -o .\dist\Crossword.exe .
```

The `-H=windowsgui` linker flag prevents an additional console window from opening when the application starts.

## Project structure

```text
.
├── assets/
│   ├── icon.ico
│   ├── logo.png
│   └── preview.png
├── crossword/
│   ├── data.go
│   ├── generator.go
│   └── generator_test.go
├── game/
│   ├── game.go
│   └── game_test.go
├── ui/
│   ├── grid.go
│   ├── sidebar.go
│   └── theme.go
├── rsrc_windows_amd64.syso
├── main.go
├── go.mod
├── go.sum
└── LICENSE
```

## Development

Format Go source files:

```bash
go fmt ./...
```

Run all tests:

```bash
go test ./...
```

## Project status

Crossword is a completed standalone learning project.
The crossword vocabulary and clues are currently built into the source code.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).

<p align="center">
  <img src="assets/logo.png" alt="Crossword logo" width="128">
</p>