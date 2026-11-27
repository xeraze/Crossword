package game

import (
	"crossword/crossword"
	"time"
)

type GameState struct {
	Grid         *crossword.CrosswordGrid
	Board        [][]rune
	SelectedRow  int
	SelectedCol  int
	IsHorizontal bool
	StartTime    time.Time
	Elapsed      time.Duration
	Finished     bool
}

func NewGame(g *crossword.CrosswordGrid) *GameState {
	board := make([][]rune, g.Height)
	for i := range board {
		board[i] = make([]rune, g.Width)
		for j := range board[i] {
			if g.Cells[i][j].IsBlack {
				board[i][j] = -1
			}
		}
	}

	gs := &GameState{
		Grid:      g,
		Board:     board,
		StartTime: time.Now(),
	}

	for row := 0; row < g.Height; row++ {
		for col := 0; col < g.Width; col++ {
			if !g.Cells[row][col].IsBlack {
				gs.SelectedRow = row
				gs.SelectedCol = col
				return gs
			}
		}
	}
	return gs
}

func (gs *GameState) SetLetter(letter rune) {
	gs.Board[gs.SelectedRow][gs.SelectedCol] = letter
	gs.moveForward()
}

func (gs *GameState) RemoveLetter() {
	if gs.Board[gs.SelectedRow][gs.SelectedCol] > 0 {
		gs.Board[gs.SelectedRow][gs.SelectedCol] = 0
	} else {
		gs.moveBackward()
		gs.Board[gs.SelectedRow][gs.SelectedCol] = 0
	}
}

func (gs *GameState) MoveUp()    { gs.move(-1, 0) }
func (gs *GameState) MoveDown()  { gs.move(1, 0) }
func (gs *GameState) MoveLeft()  { gs.move(0, -1) }
func (gs *GameState) MoveRight() { gs.move(0, 1) }

func (gs *GameState) move(dRow, dCol int) {
	for step := 1; step < 20; step++ {
		newRow := gs.SelectedRow + dRow*step
		newCol := gs.SelectedCol + dCol*step
		if newRow < 0 || newRow >= gs.Grid.Height || newCol < 0 || newCol >= gs.Grid.Width {
			break
		}
		if !gs.Grid.Cells[newRow][newCol].IsBlack {
			gs.SelectedRow = newRow
			gs.SelectedCol = newCol
			return
		}
	}
}

func (gs *GameState) moveForward() {
	if gs.IsHorizontal {
		for c := gs.SelectedCol + 1; c < gs.Grid.Width; c++ {
			if !gs.Grid.Cells[gs.SelectedRow][c].IsBlack {
				gs.SelectedCol = c
				return
			}
			break
		}
	} else {
		for r := gs.SelectedRow + 1; r < gs.Grid.Height; r++ {
			if !gs.Grid.Cells[r][gs.SelectedCol].IsBlack {
				gs.SelectedRow = r
				return
			}
			break
		}
	}
}

func (gs *GameState) moveBackward() {
	if gs.IsHorizontal {
		for c := gs.SelectedCol - 1; c >= 0; c-- {
			if !gs.Grid.Cells[gs.SelectedRow][c].IsBlack {
				gs.SelectedCol = c
				return
			}
			break
		}
	} else {
		for r := gs.SelectedRow - 1; r >= 0; r-- {
			if !gs.Grid.Cells[r][gs.SelectedCol].IsBlack {
				gs.SelectedRow = r
				return
			}
			break
		}
	}
}

func (gs *GameState) ToggleDirection() {
	gs.IsHorizontal = !gs.IsHorizontal
}

func (gs *GameState) GetCurrentClue() string {
	for _, w := range gs.Grid.PlacedWords {
		runes := []rune(w.Word)
		n := len(runes)
		if w.IsHor {
			if gs.SelectedRow == w.Row && gs.SelectedCol >= w.Col && gs.SelectedCol < w.Col+n {
				return w.Clue
			}
		} else {
			if gs.SelectedCol == w.Col && gs.SelectedRow >= w.Row && gs.SelectedRow < w.Row+n {
				return w.Clue
			}
		}
	}
	return ""
}

func (gs *GameState) CheckAnswers() {
	for _, w := range gs.Grid.PlacedWords {
		runes := []rune(w.Word)
		for i, r := range runes {
			var row, col int
			if w.IsHor {
				row, col = w.Row, w.Col+i
			} else {
				row, col = w.Row+i, w.Col
			}
			if gs.Board[row][col] != r {
				gs.Board[row][col] = -2
			}
		}
	}
	gs.Finished = gs.IsComplete()
}

func (gs *GameState) RevealLetter() {
	letter := gs.Grid.Cells[gs.SelectedRow][gs.SelectedCol].Letter
	if letter != 0 {
		gs.Board[gs.SelectedRow][gs.SelectedCol] = letter
	}
	gs.Finished = gs.IsComplete()
}

func (gs *GameState) RevealAll() {
	for _, w := range gs.Grid.PlacedWords {
		runes := []rune(w.Word)
		for i, r := range runes {
			var row, col int
			if w.IsHor {
				row, col = w.Row, w.Col+i
			} else {
				row, col = w.Row+i, w.Col
			}
			gs.Board[row][col] = r
		}
	}
	gs.Finished = true
}

func (gs *GameState) Reset() {
	for i := range gs.Board {
		for j := range gs.Board[i] {
			if gs.Grid.Cells[i][j].IsBlack {
				gs.Board[i][j] = -1
			} else {
				gs.Board[i][j] = 0
			}
		}
	}
	gs.StartTime = time.Now()
	gs.Elapsed = 0
	gs.Finished = false
}

func (gs *GameState) IsComplete() bool {
	for _, w := range gs.Grid.PlacedWords {
		runes := []rune(w.Word)
		for i, r := range runes {
			var row, col int
			if w.IsHor {
				row, col = w.Row, w.Col+i
			} else {
				row, col = w.Row+i, w.Col
			}
			if gs.Board[row][col] != r {
				return false
			}
		}
	}
	return true
}

func (gs *GameState) GetNumberAt(row, col int) int {
	return gs.Grid.Cells[row][col].Number
}
