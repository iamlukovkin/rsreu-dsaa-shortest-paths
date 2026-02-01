package terminalio

import (
	"encoding/json"
	"fmt"
	"os"
)

func ReadMatrixFromJsonFile(filePath string) [][]int {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Ошибка чтения файла:", err)
		os.Exit(1)
	}
	var matrix [][]int
	if err := json.Unmarshal(data, &matrix); err != nil {
		fmt.Println("Ошибка разбора JSON:", err)
		os.Exit(1)
	}
	return matrix
}
