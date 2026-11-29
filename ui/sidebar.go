package ui

import (
	"crossword/game"
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

type clueButton struct {
	button     *widget.Button
	number     int
	horizontal bool
}

type Sidebar struct {
	Game        *game.GameState
	Window      fyne.Window
	ClueText    *widget.Label
	TimerText   *canvas.Text
	StatusText  *canvas.Text
	OnRefresh   func()
	OnNewGame   func()
	clueList    *fyne.Container
	clueButtons []clueButton
}

func NewSidebar(gs *game.GameState) *Sidebar { return &Sidebar{Game: gs} }

func (s *Sidebar) Build() fyne.CanvasObject {
	s.ClueText = widget.NewLabel("Оберіть клітинку")
	s.ClueText.Wrapping = fyne.TextWrapWord
	s.TimerText = canvas.NewText("00:00", color.RGBA{205, 216, 230, 255})
	s.TimerText.TextSize = 22
	s.TimerText.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	s.StatusText = canvas.NewText("", color.RGBA{105, 205, 145, 255})
	s.StatusText.TextSize = 13
	s.StatusText.TextStyle = fyne.TextStyle{Bold: true}
	clueTitle := canvas.NewText("ПОТОЧНЕ ПИТАННЯ", color.RGBA{145, 160, 180, 255})
	clueTitle.TextSize = 11
	clueTitle.TextStyle = fyne.TextStyle{Bold: true}
	dirBtn := widget.NewButton("Змінити напрямок · Пробіл", func() { s.Game.ToggleDirection(); s.refresh() })
	checkBtn := widget.NewButton("Перевірити відповіді", func() { s.Game.CheckAnswers(); s.refresh() })
	checkBtn.Importance = widget.HighImportance
	hintBtn := widget.NewButton("Відкрити літеру", func() { s.Game.RevealLetter(); s.refresh() })
	revealBtn := widget.NewButton("Показати відповіді", func() {
		dialog.ShowConfirm("Показати відповіді?", "Усі відповіді будуть відкриті, а поточна гра завершиться.", func(ok bool) {
			if ok {
				s.Game.RevealAll()
				s.refresh()
			}
		}, s.Window)
	})
	newGameBtn := widget.NewButton("Нова гра", func() {
		dialog.ShowConfirm("Почати нову гру?", "Поточний прогрес буде втрачено.", func(ok bool) {
			if ok && s.OnNewGame != nil {
				s.OnNewGame()
			}
		}, s.Window)
	})
	s.clueList = s.buildClueList()
	clueScroll := container.NewVScroll(s.clueList)
	top := container.NewVBox(clueTitle, s.ClueText, widget.NewSeparator())
	bottom := container.NewVBox(s.TimerText, s.StatusText, widget.NewSeparator(), dirBtn, checkBtn, hintBtn, revealBtn, widget.NewSeparator(), newGameBtn)
	return container.NewBorder(top, bottom, nil, nil, clueScroll)
}

func (s *Sidebar) addClueSection(title string, horizontal bool) {
	heading := canvas.NewText(title, color.RGBA{175, 188, 205, 255})
	heading.TextSize = 12
	heading.TextStyle = fyne.TextStyle{Bold: true}
	s.clueList.Add(heading)
	for _, word := range s.Game.Grid.PlacedWords {
		if word.IsHor != horizontal {
			continue
		}
		w := word
		button := widget.NewButton(fmt.Sprintf("%d. %s", w.Num, w.Clue), func() { s.Game.SelectWord(w.Num, w.IsHor); s.refresh() })
		button.Alignment = widget.ButtonAlignLeading
		button.Importance = widget.LowImportance
		s.clueButtons = append(s.clueButtons, clueButton{button: button, number: w.Num, horizontal: w.IsHor})
		s.clueList.Add(button)
	}
}

func (s *Sidebar) buildClueList() *fyne.Container {
	s.clueButtons = nil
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
	s.clueButtons = nil
	s.addClueSection("ПО ГОРИЗОНТАЛІ", true)
	s.clueList.Add(widget.NewSeparator())
	s.addClueSection("ПО ВЕРТИКАЛІ", false)
	s.clueList.Refresh()
	s.Refresh()
}
func (s *Sidebar) refresh() {
	if s.OnRefresh != nil {
		s.OnRefresh()
	}
}

func (s *Sidebar) Refresh() {
	if s.Game == nil {
		return
	}
	clue := s.Game.GetCurrentClue()
	if clue == "" {
		clue = "Оберіть клітинку або питання зі списку"
	}
	s.ClueText.SetText(clue)
	elapsed := s.Game.Elapsed
	if !s.Game.Finished {
		elapsed = time.Since(s.Game.StartTime)
	}
	minutes, seconds := int(elapsed.Minutes()), int(elapsed.Seconds())%60
	s.TimerText.Text = fmt.Sprintf("%02d:%02d", minutes, seconds)
	s.TimerText.Refresh()
	if s.Game.Finished {
		if s.Game.Revealed {
			s.StatusText.Text = "Відповіді відкрито"
			s.StatusText.Color = color.RGBA{180, 170, 135, 255}
		} else {
			s.StatusText.Text = "Кросворд розв’язано"
			s.StatusText.Color = color.RGBA{105, 205, 145, 255}
		}
	} else {
		s.StatusText.Text = ""
	}
	s.StatusText.Refresh()
	active := s.Game.CurrentWord()
	for _, item := range s.clueButtons {
		importance := widget.LowImportance
		if active != nil && active.Num == item.number && active.IsHor == item.horizontal {
			importance = widget.HighImportance
		}
		if item.button.Importance != importance {
			item.button.Importance = importance
			item.button.Refresh()
		}
	}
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
					if s.Game != nil && !s.Game.Finished {
						s.Refresh()
					}
				})
			}
		}
	}()
}
