package main

import (
	"flag"
	"fmt"

	"iam-dsaa/internal/graph"
	terminalio "iam-dsaa/internal/terminal-io"
)

func main() {
	inputFile := flag.String("I", "", "JSON-matrix")
	outputFile := flag.String("O", "", "JSON-output (optional)")
	from := flag.Int("F", -1, "Source vertex")
	to := flag.Int("T", -1, "Target vertex (optional)")
	displayProcess := flag.Bool("display", false, "Display process")

	flag.Parse()

	if *inputFile == "" {
		fmt.Println("error: input file is required")
		return
	}

	matrix := terminalio.ReadMatrixFromJsonFile(*inputFile)
	g := graph.NewGraph(matrix)

	if *from == -1 {
		fmt.Println("error: source vertex is required")
		return
	}
	if *displayProcess {
		fmt.Println(g)
	}
	distances, err := g.GetShortestPaths(*from)
	if err != "" {
		fmt.Println(err)
		return
	}

	if *displayProcess {
		fmt.Printf("\nShortest distances from %d:\n", *from)
		for i, d := range distances {
			fmt.Printf("%d → %d : %d\n", *from, i, d)
		}
	}
	if *to == -1 {
		*to = g.NodesCount - 1
	}
	shortestPath, length, err := g.GetShortestPath(*from, *to)
	if err != "" {
		fmt.Println(err)
		return
	}

	if *displayProcess {
		fmt.Printf("\nShortest path %d → %d: ", *from, *to)
		for i, v := range shortestPath {
			if i > 0 {
				fmt.Print(" → ")
			}
			fmt.Print(v)
		}
		fmt.Printf("\nPath length: %d\n", length)
	}

	if *outputFile != "" {
		err := terminalio.WriteResultsToJson(
			*outputFile,
			distances,
			*from,
			*to,
			shortestPath,
		)
		if err != nil {
			fmt.Println(err)
			return
		}
	}
}
