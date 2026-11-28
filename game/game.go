package game

import (
	"time"

	"crossword/crossword"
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

func NewGame(grid *crossword.CrosswordGrid) *GameState {
	state := &GameState{Grid: grid, StartTime: time.Now(), IsHorizontal: true}
	state.Board = make([][]rune, grid.Height)
	foundSelection := false
	for row := range state.Board {
		state.Board[row] = make([]rune, grid.Width)
		for col := range state.Board[row] {
			if grid.Cells[row][col].IsBlack {
				state.Board[row][col] = -1
			} else if !foundSelection {
				state.SelectedRow, state.SelectedCol = row, col
				foundSelection = true
			}
		}
	}
	if word := state.wordAt(state.SelectedRow, state.SelectedCol, true); word == nil {
		if word := state.wordAt(state.SelectedRow, state.SelectedCol, false); word != nil {
			state.IsHorizontal = false
		}
	}
	return state
}

func (gs *GameState) validCell(row, col int) bool {
	return gs != nil && gs.Grid != nil && row >= 0 && row < gs.Grid.Height && col >= 0 && col < gs.Grid.Width && !gs.Grid.Cells[row][col].IsBlack
}

func (gs *GameState) wordAt(row, col int, horizontal bool) *crossword.PlacedWord {
	if !gs.validCell(row, col) {
		return nil
	}
	for i := range gs.Grid.PlacedWords {
		word := &gs.Grid.PlacedWords[i]
		length := len([]rune(word.Word))
		if word.IsHor != horizontal {
			continue
		}
		if horizontal && row == word.Row && col >= word.Col && col < word.Col+length {
			return word
		}
		if !horizontal && col == word.Col && row >= word.Row && row < word.Row+length {
			return word
		}
	}
	return nil
}

func (gs *GameState) CurrentWord() *crossword.PlacedWord {
	if word := gs.wordAt(gs.SelectedRow, gs.SelectedCol, gs.IsHorizontal); word != nil {
		return word
	}
	return gs.wordAt(gs.SelectedRow, gs.SelectedCol, !gs.IsHorizontal)
}

func (gs *GameState) SelectCell(row, col int) {
	if !gs.validCell(row, col) {
		return
	}
	gs.SelectedRow, gs.SelectedCol = row, col
	if gs.wordAt(row, col, gs.IsHorizontal) == nil && gs.wordAt(row, col, !gs.IsHorizontal) != nil {
		gs.IsHorizontal = !gs.IsHorizontal
	}
}

func (gs *GameState) SelectWord(number int, horizontal bool) {
	for _, word := range gs.Grid.PlacedWords {
		if word.Num == number && word.IsHor == horizontal {
			gs.SelectedRow, gs.SelectedCol = word.Row, word.Col
			gs.IsHorizontal = horizontal
			return
		}
	}
}

func (gs *GameState) SetLetter(letter rune) {
	if gs.Finished || !gs.validCell(gs.SelectedRow, gs.SelectedCol) || letter <= 0 {
		return
	}
	gs.Board[gs.SelectedRow][gs.SelectedCol] = letter
	gs.moveWithinWord(1)
	if gs.IsComplete() {
		gs.finish()
	}
}

func (gs *GameState) RemoveLetter() {
	if gs.Finished || !gs.validCell(gs.SelectedRow, gs.SelectedCol) {
		return
	}
	if gs.Board[gs.SelectedRow][gs.SelectedCol] > 0 || gs.Board[gs.SelectedRow][gs.SelectedCol] == -2 {
		gs.Board[gs.SelectedRow][gs.SelectedCol] = 0
		return
	}
	if gs.moveWithinWord(-1) {
		gs.Board[gs.SelectedRow][gs.SelectedCol] = 0
	}
}

func (gs *GameState) moveWithinWord(delta int) bool {
	word := gs.CurrentWord()
	if word == nil {
		return false
	}
	length := len([]rune(word.Word))
	index := 0
	if word.IsHor {
		index = gs.SelectedCol - word.Col
	} else {
		index = gs.SelectedRow - word.Row
	}
	next := index + delta
	if next < 0 || next >= length {
		return false
	}
	if word.IsHor {
		gs.SelectedCol = word.Col + next
	} else {
		gs.SelectedRow = word.Row + next
	}
	return true
}

func (gs *GameState) MoveLeft()  { gs.moveBy(-1, 0) }
func (gs *GameState) MoveRight() { gs.moveBy(1, 0) }
func (gs *GameState) MoveUp()    { gs.moveBy(-1, 1) }
func (gs *GameState) MoveDown()  { gs.moveBy(1, 1) }

// moveBy uses the active word when the requested axis matches its direction.
// Otherwise it changes direction only when the selected cell is an intersection.
func (gs *GameState) moveBy(delta, axis int) {
	wantHorizontal := axis == 0
	if gs.IsHorizontal == wantHorizontal {
		gs.moveWithinWord(delta)
		return
	}
	if gs.wordAt(gs.SelectedRow, gs.SelectedCol, wantHorizontal) != nil {
		gs.IsHorizontal = wantHorizontal
		gs.moveWithinWord(delta)
	}
}

func (gs *GameState) ToggleDirection() {
	if gs.wordAt(gs.SelectedRow, gs.SelectedCol, !gs.IsHorizontal) != nil {
		gs.IsHorizontal = !gs.IsHorizontal
	}
}

func (gs *GameState) GetCurrentClue() string {
	if word := gs.CurrentWord(); word != nil {
		return word.Clue
	}
	return ""
}

func (gs *GameState) CheckAnswers() {
	if gs.Finished {
		return
	}
	for _, word := range gs.Grid.PlacedWords {
		for i, expected := range []rune(word.Word) {
			row, col := word.Row, word.Col
			if word.IsHor {
				col += i
			} else {
				row += i
			}
			if gs.Board[row][col] != expected {
				gs.Board[row][col] = -2
			}
		}
	}
	if gs.IsComplete() {
		gs.finish()
	}
}

func (gs *GameState) RevealLetter() {
	if gs.Finished || !gs.validCell(gs.SelectedRow, gs.SelectedCol) {
		return
	}
	gs.Board[gs.SelectedRow][gs.SelectedCol] = gs.Grid.Cells[gs.SelectedRow][gs.SelectedCol].Letter
	if gs.IsComplete() {
		gs.finish()
	}
}

func (gs *GameState) RevealAll() {
	for _, word := range gs.Grid.PlacedWords {
		for i, letter := range []rune(word.Word) {
			row, col := word.Row, word.Col
			if word.IsHor {
				col += i
			} else {
				row += i
			}
			gs.Board[row][col] = letter
		}
	}
	gs.finish()
}

func (gs *GameState) Reset() {
	for row := range gs.Board {
		for col := range gs.Board[row] {
			if gs.Grid.Cells[row][col].IsBlack {
				gs.Board[row][col] = -1
			} else {
				gs.Board[row][col] = 0
			}
		}
	}
	gs.StartTime = time.Now()
	gs.Elapsed = 0
	gs.Finished = false
}

func (gs *GameState) IsComplete() bool {
	for _, word := range gs.Grid.PlacedWords {
		for i, expected := range []rune(word.Word) {
			row, col := word.Row, word.Col
			if word.IsHor {
				col += i
			} else {
				row += i
			}
			if gs.Board[row][col] != expected {
				return false
			}
		}
	}
	return len(gs.Grid.PlacedWords) > 0
}

func (gs *GameState) finish() {
	if gs.Finished {
		return
	}
	gs.Elapsed = time.Since(gs.StartTime)
	gs.Finished = true
}

func (gs *GameState) GetNumberAt(row, col int) int {
	if !gs.validCell(row, col) {
		return 0
	}
	return gs.Grid.Cells[row][col].Number
}
