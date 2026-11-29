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
	num, letter *canvas.Text
	rect        *canvas.Rectangle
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
	w := &CrosswordWidget{
		game:     gs,
		cellSize: cellSize,
		onTap:    onTap,
	}
	w.ExtendBaseWidget(w)
	w.rebuild()
	return w
}

func (w *CrosswordWidget) SetGame(gs *game.GameState) {
	if gs == nil || gs.Grid == nil {
		return
	}

	w.game = gs
	w.rebuild()
	w.Refresh()
}

func (w *CrosswordWidget) GetGame() *game.GameState {
	return w.game
}

func (w *CrosswordWidget) SetOnTap(onTap func(int, int)) {
	w.onTap = onTap
}

func (w *CrosswordWidget) Tapped(ev *fyne.PointEvent) {
	if w.game == nil || w.game.Grid == nil || w.cellSize <= 0 {
		return
	}

	col := int(ev.Position.X / w.cellSize)
	row := int(ev.Position.Y / w.cellSize)

	if row < 0 || row >= w.game.Grid.Height ||
		col < 0 || col >= w.game.Grid.Width {
		return
	}

	if !w.game.Grid.Cells[row][col].IsBlack && w.onTap != nil {
		w.onTap(row, col)
	}
}

func (w *CrosswordWidget) CreateRenderer() fyne.WidgetRenderer {
	return &crosswordRenderer{w: w}
}

type crosswordRenderer struct {
	w *CrosswordWidget
}

func (r *crosswordRenderer) Destroy() {}

func (r *crosswordRenderer) Layout(_ fyne.Size) {}

func (r *crosswordRenderer) MinSize() fyne.Size {
	if r.w.game == nil || r.w.game.Grid == nil {
		return fyne.NewSize(0, 0)
	}

	return fyne.NewSize(
		float32(r.w.game.Grid.Width)*r.w.cellSize,
		float32(r.w.game.Grid.Height)*r.w.cellSize,
	)
}

func (r *crosswordRenderer) Objects() []fyne.CanvasObject {
	if r.w.gridObj == nil {
		return nil
	}

	return []fyne.CanvasObject{r.w.gridObj}
}

func (r *crosswordRenderer) Refresh() {
	g := r.w.game
	if g == nil || g.Grid == nil {
		return
	}

	var active *struct {
		row, col   int
		horizontal bool
		length     int
	}

	if word := g.CurrentWord(); word != nil {
		active = &struct {
			row, col   int
			horizontal bool
			length     int
		}{
			word.Row,
			word.Col,
			word.IsHor,
			len([]rune(word.Word)),
		}
	}

	for row := 0; row < g.Grid.Height; row++ {
		for col := 0; col < g.Grid.Width; col++ {
			cr := &r.w.cells[row][col]
			cell := g.Grid.Cells[row][col]

			if cell.IsBlack {
				cr.rect.FillColor = color.RGBA{27, 31, 38, 255}
				cr.rect.StrokeColor = color.RGBA{27, 31, 38, 255}
				cr.num.Text = ""
				cr.letter.Text = ""
			} else {
				cr.rect.FillColor = color.RGBA{48, 55, 65, 255}
				cr.rect.StrokeColor = color.RGBA{72, 82, 96, 255}

				if active != nil {
					inWord := active.horizontal &&
						row == active.row &&
						col >= active.col &&
						col < active.col+active.length ||
						!active.horizontal &&
							col == active.col &&
							row >= active.row &&
							row < active.row+active.length

					if inWord {
						cr.rect.FillColor = color.RGBA{57, 75, 96, 255}
					}
				}

				if row < len(g.Errors) &&
					col < len(g.Errors[row]) &&
					g.Errors[row][col] {
					cr.rect.FillColor = color.RGBA{105, 53, 61, 255}
				}

				if row == g.SelectedRow && col == g.SelectedCol {
					cr.rect.FillColor = color.RGBA{54, 112, 174, 255}
					cr.rect.StrokeColor = color.RGBA{112, 177, 242, 255}
				}

				if cell.Number > 0 {
					cr.num.Text = fmt.Sprintf("%d", cell.Number)
				} else {
					cr.num.Text = ""
				}

				ch := g.Board[row][col]
				if ch > 0 {
					cr.letter.Text = string(ch)
					cr.letter.Color = color.RGBA{239, 243, 249, 255}
				} else if ch == -2 {
					cr.letter.Text = "?"
					cr.letter.Color = color.RGBA{255, 160, 160, 255}
				} else {
					cr.letter.Text = ""
				}
			}

			cr.rect.Refresh()
			cr.num.Refresh()
			cr.letter.Refresh()
		}
	}
}

type cellLayout struct{}

func (*cellLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(34, 34)
}

func (*cellLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) > 0 {
		objects[0].Resize(size)
		objects[0].Move(fyne.NewPos(0, 0))
	}

	if len(objects) > 1 {
		objects[1].Resize(fyne.NewSize(size.Width, 12))
		objects[1].Move(fyne.NewPos(3, 1))
	}

	if len(objects) > 2 {
		objects[2].Resize(fyne.NewSize(size.Width, size.Height))
		objects[2].Move(fyne.NewPos(0, size.Height*.23))
	}
}

func (w *CrosswordWidget) rebuild() {
	if w.game == nil || w.game.Grid == nil {
		return
	}

	g := w.game.Grid
	w.cells = make([][]cellRefs, g.Height)

	rows := make([]fyne.CanvasObject, 0, g.Height)

	for row := 0; row < g.Height; row++ {
		w.cells[row] = make([]cellRefs, g.Width)
		cells := make([]fyne.CanvasObject, 0, g.Width)

		for col := 0; col < g.Width; col++ {
			cell := g.Cells[row][col]

			rect := canvas.NewRectangle(color.RGBA{48, 55, 65, 255})
			rect.StrokeColor = color.RGBA{72, 82, 96, 255}
			rect.StrokeWidth = 1

			if cell.IsBlack {
				rect.FillColor = color.RGBA{27, 31, 38, 255}
				rect.StrokeColor = rect.FillColor
			}

			num := canvas.NewText("", color.RGBA{165, 178, 195, 255})
			num.TextSize = 9
			num.Alignment = fyne.TextAlignLeading

			if cell.Number > 0 {
				num.Text = fmt.Sprintf("%d", cell.Number)
			}

			letter := canvas.NewText("", color.RGBA{239, 243, 249, 255})
			letter.TextSize = 16
			letter.TextStyle = fyne.TextStyle{Bold: true}
			letter.Alignment = fyne.TextAlignCenter

			w.cells[row][col] = cellRefs{
				rect:   rect,
				num:    num,
				letter: letter,
			}

			content := container.New(&cellLayout{}, rect, num, letter)

			if !cell.IsBlack {
				rr, cc := row, col

				btn := widget.NewButton("", func() {
					if w.onTap != nil {
						w.onTap(rr, cc)
					}
				})
				btn.Importance = widget.LowImportance

				cells = append(cells, container.NewStack(btn, content))
			} else {
				cells = append(cells, content)
			}
		}

		rows = append(rows, container.NewHBox(cells...))
	}

	if root, ok := w.gridObj.(*fyne.Container); ok {
		root.Objects = rows
		root.Refresh()
	} else {
		w.gridObj = container.NewVBox(rows...)
	}
}
