package main

import (
	"crossword/crossword"
	"crossword/game"
	"crossword/ui"
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(&ui.DarkCrosswordTheme{})

	w := a.NewWindow("Кросворд — Історія України")
	w.Resize(fyne.NewSize(1200, 750))

	var refreshAll func()

	generateGame := func() *game.GameState {
		grid := crossword.NewCrosswordGrid(16, 14)
		wordList := crossword.GetWordList()
		for attempt := 0; attempt < 10; attempt++ {
			if grid.Generate(wordList) {
				gs := game.NewGame(grid)
				gs.IsHorizontal = true
				return gs
			}
		}
		return nil
	}

	initialGS := generateGame()
	if initialGS == nil {
		dialog.ShowInformation("Помилка", "Не вдалося згенерувати кросворд.", w)
		w.ShowAndRun()
		return
	}

	cw := ui.NewCrosswordWidget(initialGS, 34, nil)
	cw.SetOnTap(func(row, col int) {
		g := cw.GetGame()
		g.SelectedRow = row
		g.SelectedCol = col
		refreshAll()
	})

	sb := ui.NewSidebar(initialGS)
	sb.OnRefresh = func() {
		cw.Refresh()
		sb.Refresh()
		if cw.GetGame().Finished {
			elapsed := cw.GetGame().Elapsed
			minutes := int(elapsed.Minutes())
			seconds := int(elapsed.Seconds()) % 60
			dialog.ShowInformation("Вітаємо!",
				fmt.Sprintf("Кросворд розв'язано!\nЧас: %02d:%02d", minutes, seconds), w)
		}
	}
	sb.OnNewGame = func() {
		newGS := generateGame()
		if newGS == nil {
			return
		}
		cw.SetGame(newGS)
		cw.SetOnTap(func(row, col int) {
			g := cw.GetGame()
			g.SelectedRow = row
			g.SelectedCol = col
			refreshAll()
		})
		sb.Game = newGS
		sb.RebuildClues()
		refreshAll()
	}
	refreshAll = sb.OnRefresh

	titleText := canvas.NewText("КРОСВОРД", color.RGBA{120, 170, 230, 255})
	titleText.TextSize = 26
	titleText.TextStyle = fyne.TextStyle{Bold: true}
	titleText.Alignment = fyne.TextAlignCenter

	subtitleText := canvas.NewText("Історія України", color.RGBA{100, 130, 165, 255})
	subtitleText.TextSize = 13
	subtitleText.Alignment = fyne.TextAlignCenter

	header := container.NewVBox(
		layout.NewSpacer(),
		titleText,
		subtitleText,
		layout.NewSpacer(),
	)

	gridContainer := container.NewPadded(cw)
	leftPanel := container.NewBorder(header, nil, nil, nil, gridContainer)
	rightPanel := sb.Build()

	split := container.NewHSplit(leftPanel, rightPanel)
	split.SetOffset(0.58)

	w.SetContent(split)

	w.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
		g := cw.GetGame()
		switch ev.Name {
		case fyne.KeyUp:
			g.MoveUp()
		case fyne.KeyDown:
			g.MoveDown()
		case fyne.KeyLeft:
			g.MoveLeft()
		case fyne.KeyRight:
			g.MoveRight()
		case fyne.KeySpace:
			g.ToggleDirection()
		case fyne.KeyBackspace:
			g.RemoveLetter()
		case fyne.KeyEnter:
			g.ToggleDirection()
		}
		refreshAll()
	})

	w.Canvas().SetOnTypedRune(func(r rune) {
		g := cw.GetGame()
		handled := false
		if r >= 'а' && r <= 'я' {
			g.SetLetter(r - 32)
			handled = true
		} else if r >= 'А' && r <= 'Я' {
			g.SetLetter(r)
			handled = true
		} else if r == 'і' || r == 'І' {
			g.SetLetter('І')
			handled = true
		} else if r == 'ї' || r == 'Ї' {
			g.SetLetter('Ї')
			handled = true
		} else if r == 'є' || r == 'Є' {
			g.SetLetter('Є')
			handled = true
		} else if r >= 'a' && r <= 'z' {
			ru := []rune("АБВГҐДЕЄЖЗИІЇЙКЛМНОПРСТУФХЦЧШЩЬЮЯ")
			idx := int(r - 'a')
			if idx < len(ru) {
				g.SetLetter(ru[idx])
				handled = true
			}
		} else if r >= 'A' && r <= 'Z' {
			ru := []rune("АБВГҐДЕЄЖЗИІЇЙКЛМНОПРСТУФХЦЧШЩЬЮЯ")
			idx := int(r - 'A')
			if idx < len(ru) {
				g.SetLetter(ru[idx])
				handled = true
			}
		}
		if handled {
			refreshAll()
		}
	})

	done := make(chan struct{})
	sb.StartTimer(done)
	defer close(done)

	w.ShowAndRun()
}
