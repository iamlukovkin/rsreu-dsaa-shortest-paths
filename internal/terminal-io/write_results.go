package terminalio

import (
	"encoding/json"
	"os"
)

type Results struct {
	From         int   `json:"from"`
	To           *int  `json:"to,omitempty"`
	Distances    []int `json:"distances"`
	ShortestPath []int `json:"shortestPath"`
}

func WriteResultsToJson(
	filename string,
	distances []int,
	from int,
	to int,
	shortestPath []int,
) error {
	result := Results{
		From:      from,
		Distances: distances,
	}

	if to != -1 {
		result.To = &to
	}

	if shortestPath != nil {
		result.ShortestPath = shortestPath
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
