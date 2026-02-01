package terminalio

import "fmt"

func PrintMatrix(matrix [][]int) {
	for _, row := range matrix {
		for _, v := range row {
			fmt.Printf("%4d", v)
		}
		fmt.Println()
	}
}
