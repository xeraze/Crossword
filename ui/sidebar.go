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
	ClueText   *widget.Label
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
	s.ClueText = widget.NewLabel("Оберіть клітинку")
	s.ClueText.Wrapping = fyne.TextWrapWord

	s.TimerText = canvas.NewText("00:00", color.RGBA{200, 210, 225, 255})
	s.TimerText.TextSize = 22
	s.TimerText.TextStyle = fyne.TextStyle{Monospace: true}

	s.StatusText = canvas.NewText("", color.RGBA{80, 210, 110, 255})
	s.StatusText.TextSize = 14
	s.StatusText.TextStyle = fyne.TextStyle{Bold: true}

	clueTitle := canvas.NewText("ПОТОЧНЕ ПИТАННЯ", color.RGBA{160, 170, 185, 255})
	clueTitle.TextSize = 11
	clueTitle.TextStyle = fyne.TextStyle{Bold: true}

	dirBtn := widget.NewButton("Змінити напрямок · Пробіл", func() {
		s.Game.ToggleDirection()
		s.refresh()
	})
	checkBtn := widget.NewButton("Перевірити відповіді", func() {
		s.Game.CheckAnswers()
		s.refresh()
	})
	checkBtn.Importance = widget.HighImportance
	hintBtn := widget.NewButton("Відкрити літеру", func() {
		s.Game.RevealLetter()
		s.refresh()
	})
	revealBtn := widget.NewButton("Показати відповіді", func() {
		s.Game.RevealAll()
		s.refresh()
	})
	newGameBtn := widget.NewButton("Нова гра", func() {
		if s.OnNewGame != nil {
			s.OnNewGame()
		}
	})

	s.clueList = s.buildClueList()
	clueScroll := container.NewVScroll(s.clueList)
	topSection := container.NewVBox(clueTitle, s.ClueText, widget.NewSeparator())
	bottomSection := container.NewVBox(
		s.TimerText, s.StatusText, widget.NewSeparator(),
		dirBtn, checkBtn, hintBtn, revealBtn, widget.NewSeparator(), newGameBtn,
	)
	return container.NewBorder(topSection, bottomSection, nil, nil, clueScroll)
}

func (s *Sidebar) addClueSection(title string, horizontal bool) {
	sectionTitle := canvas.NewText(title, color.RGBA{180, 190, 205, 255})
	sectionTitle.TextSize = 13
	sectionTitle.TextStyle = fyne.TextStyle{Bold: true}
	s.clueList.Add(sectionTitle)

	for _, word := range s.Game.Grid.PlacedWords {
		if word.IsHor != horizontal {
			continue
		}
		w := word
		button := widget.NewButton(fmt.Sprintf("%d. %s", w.Num, w.Clue), func() {
			s.Game.SelectWord(w.Num, w.IsHor)
			s.refresh()
		})
		button.Alignment = widget.ButtonAlignLeading
		button.Importance = widget.LowImportance
		s.clueList.Add(button)
	}
}

func (s *Sidebar) buildClueList() *fyne.Container {
	list := container.NewVBox()
	s.clueList = list
	s.addClueSection("ПО ГОРИЗОНТАЛІ", true)
	list.Add(widget.NewSeparator())
	s.addClueSection("ПО ВЕРТИКАЛІ", false)
	return list
}

func (s *Sidebar) RebuildClues() {
	if s.clueList == nil {
		return
	}
	s.clueList.Objects = nil
	s.addClueSection("ПО ГОРИЗОНТАЛІ", true)
	s.clueList.Add(widget.NewSeparator())
	s.addClueSection("ПО ВЕРТИКАЛІ", false)
	s.clueList.Refresh()
}

func (s *Sidebar) refresh() {
	if s.OnRefresh != nil {
		s.OnRefresh()
	}
}

func (s *Sidebar) Refresh() {
	clue := s.Game.GetCurrentClue()
	if clue == "" {
		clue = "Оберіть клітинку або питання зі списку"
	}
	s.ClueText.SetText(clue)

	elapsed := s.Game.Elapsed
	if !s.Game.Finished {
		elapsed = time.Since(s.Game.StartTime)
	}
	minutes := int(elapsed.Minutes())
	seconds := int(elapsed.Seconds()) % 60
	s.TimerText.Text = fmt.Sprintf("%02d:%02d", minutes, seconds)
	s.TimerText.Refresh()

	if s.Game.Finished {
		s.StatusText.Text = "Кросворд розв'язано"
		s.StatusText.Color = color.RGBA{80, 170, 110, 255}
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
					if !s.Game.Finished {
						s.Refresh()
					}
				})
			}
		}
	}()
}
