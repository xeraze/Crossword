# Crossword

A desktop crossword puzzle game focused on the history of Ukraine, built with Go and [Fyne](https://fyne.io/).

The project started as a learning project to explore Go, application architecture, game-state management, crossword generation, and desktop UI development.

![Preview](assets/preview.png)

## Features

- Random crossword generation using a built-in Ukrainian history vocabulary
- Interactive crossword grid
- Horizontal and vertical navigation
- Keyboard controls and direction switching
- QWERTY-to-Ukrainian keyboard mapping
- Answer checking
- Single-letter hints
- Full answer reveal
- Elapsed-time tracking
- New puzzle generation
- Custom dark theme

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

To build the application for Windows:

```powershell
New-Item -ItemType Directory -Force .\dist
go build -ldflags="-H=windowsgui" -o .\dist\crossword.exe .
```

The `-H=windowsgui` linker flag prevents an additional console window from opening when the application starts.

The executable is placed in the local `dist/` directory. This directory is excluded from Git.

For distribution, attach compiled binaries to GitHub Releases rather than committing them to the source repository.

## Project structure

```text
.
├── assets/
│   ├── logo.png
│   ├── icon.ico
│   └── preview.png
├── crossword/
│   └── Crossword generation and grid logic
├── game/
│   └── Game state and gameplay logic
├── ui/
│   └── Fyne widgets and interface
├── dist/
│   └── Local build output (not tracked)
├── main.go
├── go.mod
└── go.sum
```

## Development

Format the source code:

```bash
gofmt -w .
```

Run the tests:

```bash
go test ./...
```

## Project status

This is a completed learning project rather than a production-grade educational platform.

The crossword vocabulary and clues are currently built into the source code.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).