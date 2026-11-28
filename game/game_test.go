package game

import (
	"testing"

	"crossword/crossword"
)

func testGrid() *crossword.CrosswordGrid {
	grid := &crossword.CrosswordGrid{
		Width:  3,
		Height: 2,
		Cells: [][]crossword.Cell{
			{{Letter: 'К'}, {Letter: 'І'}, {Letter: 'Т'}},
			{{Letter: 'А', IsBlack: true}, {Letter: 'Б', IsBlack: true}, {Letter: 'В', IsBlack: true}},
		},
		PlacedWords: []crossword.PlacedWord{
			{Word: "КІТ", Clue: "Горизонтальне питання", Row: 0, Col: 0, Num: 1, IsHor: true},
			{Word: "КА", Clue: "Вертикальне питання", Row: 0, Col: 0, Num: 1, IsHor: false},
		},
	}
	grid.Cells[1][0].IsBlack = false
	return grid
}

func TestIntersectionUsesSelectedDirection(t *testing.T) {
	state := NewGame(testGrid())
	if got := state.GetCurrentClue(); got != "Горизонтальне питання" {
		t.Fatalf("initial clue = %q", got)
	}
	state.ToggleDirection()
	if got := state.GetCurrentClue(); got != "Вертикальне питання" {
		t.Fatalf("vertical clue = %q", got)
	}
}

func TestTypingAdvancesInsideCurrentWord(t *testing.T) {
	state := NewGame(testGrid())
	state.SetLetter('К')
	if state.SelectedCol != 1 || state.SelectedRow != 0 {
		t.Fatalf("selection after typing = (%d,%d), want (0,1)", state.SelectedRow, state.SelectedCol)
	}
	state.RemoveLetter()
	if state.Board[0][0] != 0 {
		t.Fatalf("backspace did not clear previous cell: %q", state.Board[0][0])
	}
}

func TestSelectWordSetsDirectionAndStart(t *testing.T) {
	state := NewGame(testGrid())
	state.SelectWord(1, false)
	if state.IsHorizontal || state.SelectedRow != 0 || state.SelectedCol != 0 {
		t.Fatalf("vertical word selection was not applied")
	}
}
