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
	count := 0
	for i, letter := range runes {
		var r, c int
		if isHor {
			r, c = row, col+i
		} else {
			r, c = row+i, col
		}
		if !g.Cells[r][c].IsBlack && g.Cells[r][c].Letter == letter {
			count++
		}
	}
	return count
}

func (g *CrosswordGrid) placeWord(word string, row, col int, isHor bool) {
	for i, letter := range []rune(word) {
		var r, c int
		if isHor {
			r, c = row, col+i
		} else {
			r, c = row+i, col
		}
		g.Cells[r][c] = Cell{Letter: letter, IsBlack: false}
	}
}

func (g *CrosswordGrid) cellUsedByPlacedWord(row, col int) bool {
	for _, placed := range g.PlacedWords {
		length := len([]rune(placed.Word))
		if placed.IsHor {
			if row == placed.Row && col >= placed.Col && col < placed.Col+length {
				return true
			}
		} else if col == placed.Col && row >= placed.Row && row < placed.Row+length {
			return true
		}
	}
	return false
}

func (g *CrosswordGrid) removeWord(word string, row, col int, isHor bool) {
	for i := range []rune(word) {
		var r, c int
		if isHor {
			r, c = row, col+i
		} else {
			r, c = row+i, col
		}

		// Keep cells that are still occupied by a previously placed word.
		if !g.cellUsedByPlacedWord(r, c) {
			g.Cells[r][c] = Cell{IsBlack: true}
		}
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

	word := inputs[idx]
	type position struct {
		row, col int
		isHor    bool
	}

	var positions []position
	for row := 0; row < g.Height; row++ {
		for col := 0; col < g.Width; col++ {
			for _, isHor := range []bool{true, false} {
				if !g.canPlace(word.Word, row, col, isHor) {
					continue
				}
				if idx > 0 && g.countCrossings(word.Word, row, col, isHor) == 0 {
					continue
				}
				positions = append(positions, position{row, col, isHor})
			}
		}
	}

	rand.Shuffle(len(positions), func(i, j int) {
		positions[i], positions[j] = positions[j], positions[i]
	})

	for _, p := range positions {
		g.placeWord(word.Word, p.row, p.col, p.isHor)
		g.PlacedWords = append(g.PlacedWords, PlacedWord{
			Word: word.Word, Clue: word.Clue,
			Row: p.row, Col: p.col, IsHor: p.isHor,
		})

		if g.solve(inputs, idx+1) {
			return true
		}

		g.PlacedWords = g.PlacedWords[:len(g.PlacedWords)-1]
		g.removeWord(word.Word, p.row, p.col, p.isHor)
	}
	return false
}

func (g *CrosswordGrid) assignNumbers() {
	type wordPosition struct {
		row, col int
		idx      int
	}

	positions := make([]wordPosition, 0, len(g.PlacedWords))
	for i, word := range g.PlacedWords {
		positions = append(positions, wordPosition{word.Row, word.Col, i})
	}
	sort.Slice(positions, func(i, j int) bool {
		if positions[i].row != positions[j].row {
			return positions[i].row < positions[j].row
		}
		return positions[i].col < positions[j].col
	})

	startNumbers := make(map[[2]int]int)
	nextNumber := 1
	for _, p := range positions {
		key := [2]int{p.row, p.col}
		number, exists := startNumbers[key]
		if !exists {
			number = nextNumber
			startNumbers[key] = number
			g.Cells[p.row][p.col].Number = number
			nextNumber++
		}
		g.PlacedWords[p.idx].Num = number
	}
}
