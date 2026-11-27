# Crossword

A desktop crossword puzzle about the history of Ukraine, built with Go and [Fyne](https://fyne.io/).

This project was originally created as a learning project to practise Go, application structure, game-state management, crossword generation, and desktop UI development.

## Features

- Random crossword generation from a built-in Ukrainian word and clue list
- Interactive crossword grid
- Horizontal and vertical navigation
- Keyboard input and direction switching
- Answer checking
- Single-letter hints and full answer reveal
- Elapsed-time display
- New game generation

## Tech stack

- Go 1.26.5
- Fyne v2.8.1

## Requirements

- Go 1.26.5 or a compatible newer version
- A C compiler and the platform-specific dependencies required by Fyne for desktop builds

See the [Fyne installation guide](https://docs.fyne.io/started/) for platform-specific setup.

## Run locally

```bash
go mod download
go run .
```

## Build

The following command builds the Windows executable into the local `dist` directory:

```powershell
New-Item -ItemType Directory -Force dist
go build -o dist/crossword.exe .
```

The `dist/` directory is intentionally excluded from Git. Published binaries should be attached to GitHub Releases rather than committed to the source repository.

## Project structure

```text
.
├── crossword/   # Crossword grid and generation
├── game/        # Game state and gameplay logic
├── ui/          # Fyne widgets and interface
├── dist/        # Local build output (not tracked by Git)
├── main.go
├── go.mod
└── go.sum
```

## Project status

This is a completed learning project, not a production-grade educational platform. The crossword vocabulary and clues are currently embedded in the source code.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).
