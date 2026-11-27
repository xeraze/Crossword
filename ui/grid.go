package ui

import (
	"crossword/game"
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type cellRefs struct {
	bg     *canvas.Rectangle
	num    *canvas.Text
	letter *canvas.Text
}

type CrosswordWidget struct {
	widget.BaseWidget
	game     *game.GameState
	cellSize float32
	onTap    func(row, col int)
	gridObj  fyne.CanvasObject
	cells    [][]cellRefs
}

func NewCrosswordWidget(gs *game.GameState, cellSize float32, onTap func(int, int)) *CrosswordWidget {
	w := &CrosswordWidget{game: gs, cellSize: cellSize, onTap: onTap}
	w.ExtendBaseWidget(w)
	w.rebuild()
	return w
}

func (w *CrosswordWidget) SetGame(gs *game.GameState) {
	w.game = gs
	w.rebuild()
}

func (w *CrosswordWidget) GetGame() *game.GameState {
	return w.game
}

func (w *CrosswordWidget) SetOnTap(onTap func(int, int)) {
	w.onTap = onTap
}

func (w *CrosswordWidget) Tapped(ev *fyne.PointEvent) {
	col := int(ev.Position.X / w.cellSize)
	row := int(ev.Position.Y / w.cellSize)
	if row >= 0 && row < w.game.Grid.Height && col >= 0 && col < w.game.Grid.Width {
		if !w.game.Grid.Cells[row][col].IsBlack && w.onTap != nil {
			w.onTap(row, col)
		}
	}
}

func (w *CrosswordWidget) CreateRenderer() fyne.WidgetRenderer {
	return &crosswordRenderer{w: w}
}

type crosswordRenderer struct {
	w *CrosswordWidget
}

func (r *crosswordRenderer) Destroy()  {}
func (r *crosswordRenderer) Layout(_ fyne.Size) {}
func (r *crosswordRenderer) MinSize() fyne.Size {
	return fyne.NewSize(
		float32(r.w.game.Grid.Width)*r.w.cellSize,
		float32(r.w.game.Grid.Height)*r.w.cellSize,
	)
}
func (r *crosswordRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.w.gridObj}
}
func (r *crosswordRenderer) Refresh() {
	g := r.w.game
	for row := 0; row < g.Grid.Height; row++ {
		for col := 0; col < g.Grid.Width; col++ {
			cr := &r.w.cells[row][col]
			cell := g.Grid.Cells[row][col]

			if cell.IsBlack {
				cr.bg.FillColor = color.RGBA{50, 54, 60, 255}
				cr.bg.StrokeColor = color.RGBA{50, 54, 60, 255}
				cr.num.Text = ""
				cr.letter.Text = ""
			} else {
				cr.bg.FillColor = color.RGBA{255, 255, 255, 255}
				cr.bg.StrokeColor = color.RGBA{120, 120, 125, 255}

				if row == g.SelectedRow && col == g.SelectedCol {
					cr.bg.FillColor = color.RGBA{80, 140, 220, 255}
					cr.bg.StrokeColor = color.RGBA{60, 120, 200, 255}
				} else if g.Board[row][col] == -2 {
					cr.bg.FillColor = color.RGBA{255, 130, 130, 255}
				}

				if cell.Number > 0 {
					cr.num.Text = fmt.Sprintf("%d", cell.Number)
				} else {
					cr.num.Text = ""
				}

				ch := g.Board[row][col]
				if ch > 0 {
					cr.letter.Text = string(ch)
					cr.letter.Color = color.RGBA{15, 15, 20, 255}
				} else if ch == -2 {
					cr.letter.Text = "?"
					cr.letter.Color = color.RGBA{180, 30, 30, 255}
				} else {
					cr.letter.Text = ""
				}
			}

			cr.bg.Refresh()
			cr.num.Refresh()
			cr.letter.Refresh()
		}
	}
}

type cellLayout struct{}

func (cl *cellLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(34, 34)
}

func (cl *cellLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) >= 1 {
		objects[0].Resize(size)
		objects[0].Move(fyne.NewPos(0, 0))
	}
	if len(objects) >= 2 {
		objects[1].Resize(fyne.NewSize(size.Width, 12))
		objects[1].Move(fyne.NewPos(2, 0))
	}
	if len(objects) >= 3 {
		objects[2].Resize(fyne.NewSize(size.Width, size.Height))
		objects[2].Move(fyne.NewPos(0, size.Height*0.25))
	}
}

func (w *CrosswordWidget) rebuild() {
	g := w.game.Grid
	w.cells = make([][]cellRefs, g.Height)
	var rows []fyne.CanvasObject

	for row := 0; row < g.Height; row++ {
		w.cells[row] = make([]cellRefs, g.Width)
		var cells []fyne.CanvasObject
		for col := 0; col < g.Width; col++ {
			cell := g.Cells[row][col]

			bg := canvas.NewRectangle(color.RGBA{255, 255, 255, 255})
			bg.StrokeColor = color.RGBA{120, 120, 125, 255}
			bg.StrokeWidth = 1

			if cell.IsBlack {
				bg.FillColor = color.RGBA{50, 54, 60, 255}
				bg.StrokeColor = color.RGBA{50, 54, 60, 255}
			}

			numLabel := canvas.NewText("", color.RGBA{50, 50, 55, 255})
			numLabel.TextSize = 9
			numLabel.Alignment = fyne.TextAlignLeading
			if cell.Number > 0 {
				numLabel.Text = fmt.Sprintf("%d", cell.Number)
			}

			letterLabel := canvas.NewText("", color.RGBA{15, 15, 20, 255})
			letterLabel.TextSize = 16
			letterLabel.TextStyle = fyne.TextStyle{Bold: true}
			letterLabel.Alignment = fyne.TextAlignCenter

			w.cells[row][col] = cellRefs{bg: bg, num: numLabel, letter: letterLabel}

			cellContent := container.New(&cellLayout{}, bg, numLabel, letterLabel)

			if !cell.IsBlack {
				r, c := row, col
				tapBtn := widget.NewButton("", func() {
					if w.onTap != nil {
						w.onTap(r, c)
					}
				})
				outer := container.NewStack(tapBtn, cellContent)
				cells = append(cells, outer)
			} else {
				cells = append(cells, cellContent)
			}
		}
		rowBox := container.NewHBox(cells...)
		rows = append(rows, rowBox)
	}

	w.gridObj = container.NewVBox(rows...)
}
