package game

import (
	"testing"

	"crossword/crossword"
)

func testGrid() *crossword.CrosswordGrid {
	g := crossword.NewCrosswordGrid(2, 2)
	g.Cells[0][0] = crossword.Cell{Letter: 'А', Number: 1}
	g.Cells[0][1] = crossword.Cell{Letter: 'Б'}
	g.Cells[1][0] = crossword.Cell{Letter: 'В'}
	g.PlacedWords = []crossword.PlacedWord{
		{Word: "АБ", Clue: "Горизонталь", Row: 0, Col: 0, Num: 1, IsHor: true},
		{Word: "АВ", Clue: "Вертикаль", Row: 0, Col: 0, Num: 1, IsHor: false},
	}
	return g
}

func TestCheckAnswersPreservesInputAndMarksErrors(t *testing.T) {
	gs := NewGame(testGrid())
	gs.Board[0][0] = 'А'
	gs.Board[0][1] = 'Г'
	gs.CheckAnswers()
	if gs.Board[0][1] != 'Г' {
		t.Fatalf("wrong input was changed: got %q", gs.Board[0][1])
	}
	if !gs.Errors[0][1] {
		t.Fatal("wrong cell was not marked")
	}
	if !gs.Errors[1][0] {
		t.Fatal("empty cell was not marked")
	}
	if gs.Errors[0][0] {
		t.Fatal("correct crossing cell was marked")
	}
}

func TestSetLetterClearsErrorAndCompletesGame(t *testing.T) {
	gs := NewGame(testGrid())
	gs.Errors[0][0] = true
	gs.SetLetter('А')
	if gs.Errors[0][0] {
		t.Fatal("entering a letter should clear the error state")
	}
	gs.SetLetter('Б')
	gs.SelectCell(1, 0)
	gs.SetLetter('В')
	if !gs.Finished {
		t.Fatal("correctly completed crossword should finish")
	}
}

func TestSelectWordDistinguishesSameNumberByDirection(t *testing.T) {
	gs := NewGame(testGrid())
	gs.SelectWord(1, false)
	if gs.IsHorizontal {
		t.Fatal("vertical clue should select vertical direction")
	}
	if gs.SelectedRow != 0 || gs.SelectedCol != 0 {
		t.Fatal("unexpected selected start cell")
	}
}
