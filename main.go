package main

import (
	"crossword/crossword"
	"crossword/game"
	"crossword/ui"
	_ "embed"
	"fmt"
	"image/color"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
)

//go:embed assets/logo.png
var appLogo []byte

func main() {
	a := app.New()
	a.Settings().SetTheme(&ui.DarkCrosswordTheme{})

	appIcon := fyne.NewStaticResource("logo.png", appLogo)
	a.SetIcon(appIcon)

	w := a.NewWindow("Кросворд — Історія України")
	w.SetIcon(appIcon)
	w.Resize(fyne.NewSize(1200, 750))
	w.SetFixedSize(false)

	generateGame := func() *game.GameState {
		words := crossword.GetWordList()

		for attempt := 0; attempt < 20; attempt++ {
			grid := crossword.NewCrosswordGrid(16, 14)
			if grid.Generate(words) {
				return game.NewGame(grid)
			}
		}

		return nil
	}

	initial := generateGame()
	if initial == nil {
		dialog.ShowInformation(
			"Помилка",
			"Не вдалося згенерувати кросворд. Спробуйте запустити гру ще раз.",
			w,
		)
		w.ShowAndRun()
		return
	}

	cw := ui.NewCrosswordWidget(initial, 34, nil)
	sb := ui.NewSidebar(initial)
	sb.Window = w

	winShown := false

	refreshAll := func() {
		cw.Refresh()
		sb.Refresh()

		if cw.GetGame().Finished && !cw.GetGame().Revealed && !winShown {
			winShown = true

			elapsed := cw.GetGame().Elapsed
			minutes := int(elapsed.Minutes())
			seconds := int(elapsed.Seconds()) % 60

			dialog.ShowInformation(
				"Вітаємо!",
				fmt.Sprintf("Кросворд розв'язано!\nЧас: %02d:%02d", minutes, seconds),
				w,
			)
		}
	}

	cw.SetOnTap(func(row, col int) {
		cw.GetGame().SelectCell(row, col)
		refreshAll()
	})

	sb.OnRefresh = refreshAll

	sb.OnNewGame = func() {
		newGame := generateGame()
		if newGame == nil {
			dialog.ShowInformation(
				"Помилка",
				"Не вдалося згенерувати новий кросворд.",
				w,
			)
			return
		}

		winShown = false
		cw.SetGame(newGame)
		sb.Game = newGame
		sb.RebuildClues()
		refreshAll()
	}

	title := canvas.NewText(
		"КРОСВОРД",
		color.RGBA{125, 175, 235, 255},
	)
	title.TextSize = 26
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	subtitle := canvas.NewText(
		"Історія України",
		color.RGBA{155, 170, 190, 255},
	)
	subtitle.TextSize = 13
	subtitle.Alignment = fyne.TextAlignCenter

	header := container.NewVBox(
		layout.NewSpacer(),
		title,
		subtitle,
		layout.NewSpacer(),
	)

	gridScroll := container.NewScroll(cw)
	leftPanel := container.NewBorder(
		header,
		nil,
		nil,
		nil,
		container.NewPadded(gridScroll),
	)

	rightPanel := sb.Build()

	split := container.NewHSplit(leftPanel, rightPanel)
	split.SetOffset(0.58)

	w.SetContent(split)

	w.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
		g := cw.GetGame()
		if g == nil || g.Finished {
			return
		}

		switch ev.Name {
		case fyne.KeyUp:
			g.MoveUp()
		case fyne.KeyDown:
			g.MoveDown()
		case fyne.KeyLeft:
			g.MoveLeft()
		case fyne.KeyRight:
			g.MoveRight()
		case fyne.KeySpace, fyne.KeyEnter:
			g.ToggleDirection()
		case fyne.KeyBackspace:
			g.RemoveLetter()
		default:
			return
		}

		refreshAll()
	})

	// Physical QWERTY positions mapped to the Ukrainian keyboard layout.
	const latinKeys = "qwertyuiop[]asdfghjkl;'zxcvbnm,."
	const ukrainianKeys = "йцукенгшщзхїфівапролджєячсмитьбю"

	keyMap := make(map[rune]rune, len(latinKeys))
	ukrainianRunes := []rune(ukrainianKeys)

	for i, key := range latinKeys {
		keyMap[key] = ukrainianRunes[i]
	}

	w.Canvas().SetOnTypedRune(func(input rune) {
		g := cw.GetGame()
		if g == nil || g.Finished {
			return
		}

		letter := unicode.ToUpper(input)

		if mapped, ok := keyMap[unicode.ToLower(input)]; ok {
			letter = unicode.ToUpper(mapped)
		}

		if strings.ContainsRune("АБВГҐДЕЄЖЗИІЇЙКЛМНОПРСТУФХЦЧШЩЬЮЯ", letter) {
			g.SetLetter(letter)
			refreshAll()
		}
	})

	done := make(chan struct{})
	sb.StartTimer(done)
	defer close(done)

	w.ShowAndRun()
}
