package main

import (
	"os"
	"sudoku/piscine"
)

func main() {
	args := os.Args[1:]
	if len(args) != 9 {
		piscine.PrintError()
		return
	}

	var board [9][9]rune
	for i := 0; i < 9; i++ {
		if len(args[i]) != 9 {
			piscine.PrintError()
			return
		}
		for j := 0; j < 9; j++ {
			r := rune(args[i][j])
			if (r >= '1' && r <= '9') || r == '.' {
				board[i][j] = r
			} else {
				piscine.PrintError()
				return
			}
		}
	}

	if piscine.SolveSudoku(&board) {
		piscine.PrintBoard(board)
	} else {
		piscine.PrintError()
	}
}
