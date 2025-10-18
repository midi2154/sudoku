package piscine

import "github.com/01-edu/z01"

func SolveSudoku(board *[9][9]rune) bool {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[i][j] == '.' {
				for ch := '1'; ch <= '9'; ch++ {
					if IsValid(*board, i, j, ch) {
						board[i][j] = ch
						if SolveSudoku(board) {
							return true
						}
						board[i][j] = '.'
					}
				}
				return false
			}
		}
	}
	return true
}

func IsValid(board [9][9]rune, row, col int, ch rune) bool {
	for i := 0; i < 9; i++ {
		if board[row][i] == ch || board[i][col] == ch {
			return false
		}
	}
	startRow := (row / 3) * 3
	startCol := (col / 3) * 3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j] == ch {
				return false
			}
		}
	}
	return true
}

func PrintBoard(board [9][9]rune) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			z01.PrintRune(board[i][j])
			if j < 8 {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}

func PrintError() {
	for _, r := range "Error\n" {
		z01.PrintRune(r)
	}
}
