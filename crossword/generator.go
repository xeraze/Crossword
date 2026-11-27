package crossword

import (
	"math/rand"
	"sort"
)

type Cell struct {
	Letter  rune
	Number  int
	IsBlack bool
}

type PlacedWord struct {
	Word  string
	Clue  string
	Row   int
	Col   int
	Num   int
	IsHor bool
}

type CrosswordGrid struct {
	Cells       [][]Cell
	Width       int
	Height      int
	PlacedWords []PlacedWord
}

func NewCrosswordGrid(w, h int) *CrosswordGrid {
	cells := make([][]Cell, h)
	for i := range cells {
		cells[i] = make([]Cell, w)
		for j := range cells[i] {
			cells[i][j] = Cell{IsBlack: true}
		}
	}
	return &CrosswordGrid{Cells: cells, Width: w, Height: h}
}

func (g *CrosswordGrid) canPlace(word string, row, col int, isHor bool) bool {
	runes := []rune(word)
	n := len(runes)

	if isHor {
		if col < 0 || col+n > g.Width || row < 0 || row >= g.Height {
			return false
		}
		if col > 0 && !g.Cells[row][col-1].IsBlack {
			return false
		}
		if col+n < g.Width && !g.Cells[row][col+n].IsBlack {
			return false
		}
	} else {
		if row < 0 || row+n > g.Height || col < 0 || col >= g.Width {
			return false
		}
		if row > 0 && !g.Cells[row-1][col].IsBlack {
			return false
		}
		if row+n < g.Height && !g.Cells[row+n][col].IsBlack {
			return false
		}
	}

	for i := 0; i < n; i++ {
		var r, c int
		if isHor {
			r, c = row, col+i
		} else {
			r, c = row+i, col
		}
		cell := g.Cells[r][c]
		if !cell.IsBlack {
			if cell.Letter != runes[i] {
				return false
			}
		} else {
			if isHor {
				if r > 0 && !g.Cells[r-1][c].IsBlack {
					return false
				}
				if r < g.Height-1 && !g.Cells[r+1][c].IsBlack {
					return false
				}
			} else {
				if c > 0 && !g.Cells[r][c-1].IsBlack {
					return false
				}
				if c < g.Width-1 && !g.Cells[r][c+1].IsBlack {
					return false
				}
			}
		}
	}
	return true
}

func (g *CrosswordGrid) countCrossings(word string, row, col int, isHor bool) int {
	runes := []rune(word)
	n := len(runes)
	count := 0
	for i := 0; i < n; i++ {
		var r, c int
		if isHor {
			r, c = row, col+i
		} else {
			r, c = row+i, col
		}
		if !g.Cells[r][c].IsBlack && g.Cells[r][c].Letter == runes[i] {
			count++
		}
	}
	return count
}

func (g *CrosswordGrid) placeWord(word string, row, col int, isHor bool) {
	runes := []rune(word)
	for i, r := range runes {
		var cr, cc int
		if isHor {
			cr, cc = row, col+i
		} else {
			cr, cc = row+i, col
		}
		g.Cells[cr][cc] = Cell{Letter: r, IsBlack: false}
	}
}

func (g *CrosswordGrid) removeWord(word string, row, col int, isHor bool) {
	runes := []rune(word)
	for i := range runes {
		var cr, cc int
		if isHor {
			cr, cc = row, col+i
		} else {
			cr, cc = row+i, col
		}
		g.Cells[cr][cc] = Cell{IsBlack: true}
	}
}

type wordInput struct {
	Word string
	Clue string
}

func GetWordList() []wordInput {
	return []wordInput{
		{"КОНСТИТУЦІЯ", "Основний закон держави, що визначає її устрій та права громадян"},
		{"КОЗАЦТВО", "Вільне військове братерство, основа української державності"},
		{"ГЕТЬМАН", "Головний отаман козацького війська"},
		{"СІЧ", "Козацька столиця на острові Хортиця"},
		{"БАТАРЕЯ", "Артилерійський підрозділ козацького війська"},
		{"ОРДЕН", "Нагорода за заслуги перед державою"},
		{"ВІЙСЬКО", "Збройні сили козацької держави"},
		{"КЛЮЧ", "Символ влади та оборони фортеці"},
		{"УКРАЇНА", "Батьківщина козацтва та незалежна держава"},
		{"ВОЛЯ", "Головна цінність і мета боротьби козаків"},
		{"ДУХ", "Сила духу, що об'єднує націю"},
		{"МЕЧ", "Зброя козацького воїна"},
		{"СОБОР", "Зібрання або храм — символ єдності"},
		{"РАДА", "Козацьке зібрання для прийняття рішень"},
		{"КНЯЗЬ", "Правитель Київської Русі"},
	}
}

func (g *CrosswordGrid) Generate(inputs []wordInput) bool {
	sorted := make([]wordInput, len(inputs))
	copy(sorted, inputs)
	rand.Shuffle(len(sorted), func(i, j int) {
		sorted[i], sorted[j] = sorted[j], sorted[i]
	})

	for i := range g.Cells {
		for j := range g.Cells[i] {
			g.Cells[i][j] = Cell{IsBlack: true}
		}
	}
	g.PlacedWords = nil

	return g.solve(sorted, 0)
}

func (g *CrosswordGrid) solve(inputs []wordInput, idx int) bool {
	if idx == len(inputs) {
		g.assignNumbers()
		return true
	}

	w := inputs[idx]
	type pos struct {
		row, col int
		isHor    bool
	}
	var positions []pos
	for row := 0; row < g.Height; row++ {
		for col := 0; col < g.Width; col++ {
			for _, isHor := range []bool{true, false} {
				if g.canPlace(w.Word, row, col, isHor) {
					if idx > 0 && g.countCrossings(w.Word, row, col, isHor) == 0 {
						continue
					}
					positions = append(positions, pos{row, col, isHor})
				}
			}
		}
	}
	rand.Shuffle(len(positions), func(i, j int) {
		positions[i], positions[j] = positions[j], positions[i]
	})

	for _, p := range positions {
		g.placeWord(w.Word, p.row, p.col, p.isHor)
		g.PlacedWords = append(g.PlacedWords, PlacedWord{
			Word: w.Word, Clue: w.Clue, Row: p.row, Col: p.col, IsHor: p.isHor,
		})
		if g.solve(inputs, idx+1) {
			return true
		}
		g.PlacedWords = g.PlacedWords[:len(g.PlacedWords)-1]
		g.removeWord(w.Word, p.row, p.col, p.isHor)
	}
	return false
}

func (g *CrosswordGrid) assignNumbers() {
	type wordPos struct {
		row, col int
		isHor    bool
		idx      int
	}
	var positions []wordPos
	for i, w := range g.PlacedWords {
		positions = append(positions, wordPos{w.Row, w.Col, w.IsHor, i})
	}
	sort.Slice(positions, func(i, j int) bool {
		if positions[i].row != positions[j].row {
			return positions[i].row < positions[j].row
		}
		return positions[i].col < positions[j].col
	})
	num := 1
	for _, p := range positions {
		g.Cells[p.row][p.col].Number = num
		g.PlacedWords[p.idx].Num = num
		num++
	}
}
