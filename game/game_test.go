package game

import (
	"testing"
	"time"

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

func TestRemoveLetterMovesBackWhenCurrentCellIsEmpty(t *testing.T) {
	gs := NewGame(testGrid())

	gs.SetLetter('А')
	gs.RemoveLetter()

	if gs.SelectedRow != 0 || gs.SelectedCol != 0 {
		t.Fatal("backspace should move to the previous cell")
	}
	if gs.Board[0][0] != 0 {
		t.Fatal("previous letter was not removed")
	}
}

func TestRevealLetterFillsCurrentCellAndClearsError(t *testing.T) {
	gs := NewGame(testGrid())
	gs.Errors[0][0] = true

	gs.RevealLetter()

	if gs.Board[0][0] != 'А' {
		t.Fatalf("expected revealed letter А, got %q", gs.Board[0][0])
	}
	if gs.Errors[0][0] {
		t.Fatal("revealing a letter should clear its error state")
	}
	if gs.Finished {
		t.Fatal("revealing one letter should not finish the game")
	}
}

func TestRevealAllFillsGridAndFinishesGame(t *testing.T) {
	gs := NewGame(testGrid())
	gs.Board[0][1] = 'Г'

	gs.RevealAll()

	if !gs.Revealed {
		t.Fatal("game should be marked as revealed")
	}
	if !gs.Finished {
		t.Fatal("revealing all answers should finish the game")
	}

	expected := map[[2]int]rune{
		{0, 0}: 'А',
		{0, 1}: 'Б',
		{1, 0}: 'В',
	}

	for position, letter := range expected {
		row, col := position[0], position[1]
		if gs.Board[row][col] != letter {
			t.Fatalf(
				"cell [%d][%d]: expected %q, got %q",
				row, col, letter, gs.Board[row][col],
			)
		}
	}
}

func TestResetRestoresInitialGameState(t *testing.T) {
	gs := NewGame(testGrid())

	gs.Board[0][0] = 'А'
	gs.Errors[0][1] = true
	gs.Elapsed = 10 * time.Second
	gs.Finished = true
	gs.Revealed = true

	gs.Reset()

	if gs.Finished || gs.Revealed {
		t.Fatal("reset should clear finished and revealed states")
	}
	if gs.Elapsed != 0 {
		t.Fatal("reset should clear elapsed time")
	}

	for row := range gs.Board {
		for col := range gs.Board[row] {
			if gs.Errors[row][col] {
				t.Fatalf("error state remained at [%d][%d]", row, col)
			}

			if gs.Grid.Cells[row][col].IsBlack {
				if gs.Board[row][col] != -1 {
					t.Fatalf("black cell [%d][%d] was not restored", row, col)
				}
			} else if gs.Board[row][col] != 0 {
				t.Fatalf("letter remained at [%d][%d]", row, col)
			}
		}
	}
}
