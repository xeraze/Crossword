package crossword

import "testing"

func wordCell(word PlacedWord, index int) (int, int) {
	if word.IsHor {
		return word.Row, word.Col + index
	}
	return word.Row + index, word.Col
}

func TestNewCrosswordGridInitializesBlackCells(t *testing.T) {
	const width, height = 5, 4

	grid := NewCrosswordGrid(width, height)

	if grid.Width != width || grid.Height != height {
		t.Fatalf(
			"unexpected grid dimensions: got %dx%d",
			grid.Width, grid.Height,
		)
	}

	for row := range grid.Cells {
		for col := range grid.Cells[row] {
			cell := grid.Cells[row][col]

			if !cell.IsBlack {
				t.Fatalf("cell [%d][%d] should initially be black", row, col)
			}
			if cell.Letter != 0 || cell.Number != 0 {
				t.Fatalf("cell [%d][%d] contains unexpected data", row, col)
			}
		}
	}
}

func TestGeneratePlacesIntersectingWords(t *testing.T) {
	grid := NewCrosswordGrid(7, 7)

	inputs := []wordInput{
		{Word: "АБА", Clue: "First test word"},
		{Word: "АВА", Clue: "Second test word"},
	}

	if !grid.Generate(inputs) {
		t.Fatal("generator failed to place words that can intersect")
	}

	if len(grid.PlacedWords) != len(inputs) {
		t.Fatalf(
			"expected %d placed words, got %d",
			len(inputs), len(grid.PlacedWords),
		)
	}

	starts := make(map[int][2]int)

	for _, placed := range grid.PlacedWords {
		letters := []rune(placed.Word)

		if len(letters) == 0 {
			t.Fatal("generator placed an empty word")
		}

		if placed.Num <= 0 {
			t.Fatalf("word %q has an invalid number", placed.Word)
		}

		if placed.Row < 0 || placed.Row >= grid.Height ||
			placed.Col < 0 || placed.Col >= grid.Width {
			t.Fatalf("word %q starts outside the grid", placed.Word)
		}

		if placed.IsHor && placed.Col+len(letters) > grid.Width {
			t.Fatalf("horizontal word %q exceeds grid width", placed.Word)
		}

		if !placed.IsHor && placed.Row+len(letters) > grid.Height {
			t.Fatalf("vertical word %q exceeds grid height", placed.Word)
		}

		start := [2]int{placed.Row, placed.Col}

		if previous, exists := starts[placed.Num]; exists && previous != start {
			t.Fatalf("number %d was assigned to different start cells", placed.Num)
		}
		starts[placed.Num] = start

		if got := grid.Cells[placed.Row][placed.Col].Number; got != placed.Num {
			t.Fatalf(
				"word %q: start cell has number %d, expected %d",
				placed.Word, got, placed.Num,
			)
		}

		for i, expected := range letters {
			row, col := wordCell(placed, i)
			cell := grid.Cells[row][col]

			if cell.IsBlack {
				t.Fatalf("word %q occupies black cell [%d][%d]", placed.Word, row, col)
			}
			if cell.Letter != expected {
				t.Fatalf(
					"word %q: cell [%d][%d] has %q, expected %q",
					placed.Word, row, col, cell.Letter, expected,
				)
			}
		}
	}

	for i := 0; i < len(grid.PlacedWords); i++ {
		for j := i + 1; j < len(grid.PlacedWords); j++ {
			first := grid.PlacedWords[i]
			second := grid.PlacedWords[j]
			crossed := false

			for a, firstLetter := range []rune(first.Word) {
				firstRow, firstCol := wordCell(first, a)

				for b, secondLetter := range []rune(second.Word) {
					secondRow, secondCol := wordCell(second, b)

					if firstRow == secondRow && firstCol == secondCol {
						if firstLetter != secondLetter {
							t.Fatalf(
								"words %q and %q overlap with different letters",
								first.Word, second.Word,
							)
						}
						crossed = true
					}
				}
			}

			if !crossed {
				t.Fatalf("words %q and %q do not intersect", first.Word, second.Word)
			}
		}
	}

	for number := 1; number <= len(starts); number++ {
		if _, exists := starts[number]; !exists {
			t.Fatalf("word numbering is missing number %d", number)
		}
	}
}

func TestGenerateFailsWhenWordsCannotCrossAndClearsGrid(t *testing.T) {
	grid := NewCrosswordGrid(7, 7)

	inputs := []wordInput{
		{Word: "АБВ", Clue: "First word"},
		{Word: "ГДЕ", Clue: "Second word"},
	}

	if grid.Generate(inputs) {
		t.Fatal("generator should fail when words have no common letters")
	}

	if len(grid.PlacedWords) != 0 {
		t.Fatal("failed generation should not leave placed words")
	}

	for row := range grid.Cells {
		for col := range grid.Cells[row] {
			cell := grid.Cells[row][col]

			if !cell.IsBlack {
				t.Fatalf("failed generation left an occupied cell at [%d][%d]", row, col)
			}
			if cell.Letter != 0 || cell.Number != 0 {
				t.Fatalf("failed generation left data at [%d][%d]", row, col)
			}
		}
	}
}

func TestAssignNumbersSharesNumbersAtSameStartingCell(t *testing.T) {
	grid := NewCrosswordGrid(4, 4)

	grid.Cells[0][0] = Cell{Letter: 'А'}
	grid.Cells[0][1] = Cell{Letter: 'Б'}
	grid.Cells[1][0] = Cell{Letter: 'В'}

	grid.Cells[2][1] = Cell{Letter: 'Г'}
	grid.Cells[2][2] = Cell{Letter: 'Д'}
	grid.Cells[3][1] = Cell{Letter: 'Е'}

	grid.PlacedWords = []PlacedWord{
		{Word: "АБ", Row: 0, Col: 0, IsHor: true},
		{Word: "АВ", Row: 0, Col: 0, IsHor: false},
		{Word: "ГД", Row: 2, Col: 1, IsHor: true},
		{Word: "ГЕ", Row: 2, Col: 1, IsHor: false},
	}

	grid.assignNumbers()

	expected := []int{1, 1, 2, 2}

	for i, word := range grid.PlacedWords {
		if word.Num != expected[i] {
			t.Fatalf(
				"word %q: expected number %d, got %d",
				word.Word, expected[i], word.Num,
			)
		}
	}

	if grid.Cells[0][0].Number != 1 {
		t.Fatal("first starting cell should have number 1")
	}
	if grid.Cells[2][1].Number != 2 {
		t.Fatal("second starting cell should have number 2")
	}
}
