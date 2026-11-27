package ui

import (
	"crossword/game"
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type Sidebar struct {
	Game       *game.GameState
	ClueText   *canvas.Text
	TimerText  *canvas.Text
	StatusText *canvas.Text
	OnRefresh  func()
	OnNewGame  func()
	clueList   *fyne.Container
}

func NewSidebar(gs *game.GameState) *Sidebar {
	return &Sidebar{Game: gs}
}

func (s *Sidebar) Build() fyne.CanvasObject {
	s.ClueText = canvas.NewText("Оберіть клітинку", color.RGBA{220, 225, 235, 255})
	s.ClueText.TextSize = 14
	s.ClueText.TextStyle = fyne.TextStyle{Bold: true}

	s.TimerText = canvas.NewText("00:00", color.RGBA{200, 210, 225, 255})
	s.TimerText.TextSize = 22
	s.TimerText.TextStyle = fyne.TextStyle{Monospace: true}

	s.StatusText = canvas.NewText("", color.RGBA{80, 210, 110, 255})
	s.StatusText.TextSize = 14
	s.StatusText.TextStyle = fyne.TextStyle{Bold: true}

	clueTitle := canvas.NewText("Поточне питання:", color.RGBA{160, 170, 185, 255})
	clueTitle.TextSize = 11

	dirBtn := widget.NewButton("Змінити напрямок (Пробіл)", func() {
		s.Game.ToggleDirection()
		if s.OnRefresh != nil {
			s.OnRefresh()
		}
	})

	checkBtn := widget.NewButton("Перевірити", func() {
		s.Game.CheckAnswers()
		if s.OnRefresh != nil {
			s.OnRefresh()
		}
	})
	checkBtn.Importance = widget.HighImportance

	hintBtn := widget.NewButton("Підказка (літера)", func() {
		s.Game.RevealLetter()
		if s.OnRefresh != nil {
			s.OnRefresh()
		}
	})

	revealBtn := widget.NewButton("Показати відповіді", func() {
		s.Game.RevealAll()
		if s.OnRefresh != nil {
			s.OnRefresh()
		}
	})

	resetBtn := widget.NewButton("Нове слово", func() {
		if s.OnNewGame != nil {
			s.OnNewGame()
		}
	})

	s.clueList = s.buildClueList()

	clueScroll := container.NewVScroll(s.clueList)

	topSection := container.NewVBox(
		clueTitle,
		s.ClueText,
		widget.NewSeparator(),
	)

	bottomSection := container.NewVBox(
		s.TimerText,
		s.StatusText,
		widget.NewSeparator(),
		dirBtn,
		checkBtn,
		hintBtn,
		revealBtn,
		widget.NewSeparator(),
		resetBtn,
	)

	return container.NewBorder(topSection, bottomSection, nil, nil, clueScroll)
}

func (s *Sidebar) buildClueList() *fyne.Container {
	acrossTitle := canvas.NewText("По горизонталі:", color.RGBA{180, 190, 205, 255})
	acrossTitle.TextSize = 13
	acrossTitle.TextStyle = fyne.TextStyle{Bold: true}

	downTitle := canvas.NewText("По вертикалі:", color.RGBA{180, 190, 205, 255})
	downTitle.TextSize = 13
	downTitle.TextStyle = fyne.TextStyle{Bold: true}

	list := container.NewVBox(acrossTitle)
	for _, w := range s.Game.Grid.PlacedWords {
		if w.IsHor {
			t := canvas.NewText(fmt.Sprintf("%d. %s", w.Num, w.Clue), color.RGBA{185, 195, 210, 255})
			t.TextSize = 11
			list.Add(t)
		}
	}
	list.Add(widget.NewSeparator())
	list.Add(downTitle)
	for _, w := range s.Game.Grid.PlacedWords {
		if !w.IsHor {
			t := canvas.NewText(fmt.Sprintf("%d. %s", w.Num, w.Clue), color.RGBA{185, 195, 210, 255})
			t.TextSize = 11
			list.Add(t)
		}
	}
	return list
}

func (s *Sidebar) RebuildClues() {
	for _, obj := range s.clueList.Objects {
		s.clueList.Remove(obj)
	}

	acrossTitle := canvas.NewText("По горизонталі:", color.RGBA{180, 190, 205, 255})
	acrossTitle.TextSize = 13
	acrossTitle.TextStyle = fyne.TextStyle{Bold: true}

	downTitle := canvas.NewText("По вертикалі:", color.RGBA{180, 190, 205, 255})
	downTitle.TextSize = 13
	downTitle.TextStyle = fyne.TextStyle{Bold: true}

	s.clueList.Add(acrossTitle)
	for _, w := range s.Game.Grid.PlacedWords {
		if w.IsHor {
			t := canvas.NewText(fmt.Sprintf("%d. %s", w.Num, w.Clue), color.RGBA{185, 195, 210, 255})
			t.TextSize = 11
			s.clueList.Add(t)
		}
	}
	s.clueList.Add(widget.NewSeparator())
	s.clueList.Add(downTitle)
	for _, w := range s.Game.Grid.PlacedWords {
		if !w.IsHor {
			t := canvas.NewText(fmt.Sprintf("%d. %s", w.Num, w.Clue), color.RGBA{185, 195, 210, 255})
			t.TextSize = 11
			s.clueList.Add(t)
		}
	}
	s.clueList.Refresh()
}

func (s *Sidebar) Refresh() {
	clue := s.Game.GetCurrentClue()
	if clue == "" {
		clue = "Оберіть клітинку"
	}
	s.ClueText.Text = clue
	s.ClueText.Refresh()

	elapsed := s.Game.Elapsed
	minutes := int(elapsed.Minutes())
	seconds := int(elapsed.Seconds()) % 60
	s.TimerText.Text = fmt.Sprintf("%02d:%02d", minutes, seconds)
	s.TimerText.Refresh()

	if s.Game.Finished {
		s.StatusText.Text = "Вітаємо! Кросворд розв'язано!"
		s.StatusText.Color = color.RGBA{80, 210, 110, 255}
	} else {
		s.StatusText.Text = ""
	}
	s.StatusText.Refresh()
}

func (s *Sidebar) StartTimer(done chan struct{}) {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				fyne.Do(func() {
					s.Game.Elapsed = time.Since(s.Game.StartTime)
					s.Refresh()
				})
			}
		}
	}()
}
