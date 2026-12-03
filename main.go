package main

import (
	"flag"
	"fmt"
	"time"

	"steveandkureen/advent_2026/internal"
	puzzels "steveandkureen/advent_2026/puzzles"
)

func main() {
	flag := parseCommandLine()

	internal.ShowOutput = *flag.ShowOutput
	var result int

	data, err := LoadPuzzleData(flag.Day, flag.Puzzle)

	start := time.Now()
	switch *flag.Day {
	default:
		internal.LogOutput("Day not found: %d\n", *flag.Day)
	case 1:
		result = puzzels.FindCommonIds(data, *flag.IsHard)
	case 2:
		result = puzzels.RunRobotProgram(data, *flag.IsHard)
	case 3:
		result = puzzels.FindTreeSquares(data, *flag.IsHard)
	}
	internal.ShowOutput = true
	if err != nil {
		internal.LogOutput("Puzzel failed: %s\n", err)
	}
	internal.LogOutput("result: %d\n", result)
	elapsed := time.Since(start)
	internal.LogOutput("Execution time: %s\n", elapsed)
}

type CommandLineArgs struct {
	Day        *int
	Puzzle     *int
	IsHard     *bool
	ShowOutput *bool
}

func parseCommandLine() CommandLineArgs {
	day := flag.Int("day", 1, "what day to run")
	puzzle := flag.Int("puzzle", 0, "0=example, 1=easy, 2=hard")
	isHard := flag.Bool("hard", false, "true for hard")
	showOutput := flag.Bool("showOutput", true, "true for logging")

	flag.Parse()

	internal.LogOutput("Executing day: %d\n", *day)
	internal.LogOutput("Executing puzzle: %d\n", *puzzle)

	return CommandLineArgs{day, puzzle, isHard, showOutput}
}

func LoadPuzzleData(day *int, puzzle *int) (string, error) {
	var file string
	switch *puzzle {
	default:
		file = "example.txt"
	case 1:
		file = "easy.txt"
	case 2:
		file = "hard.txt"
	}
	file = fmt.Sprintf("./data/day%d/%s", *day, file)
	internal.LogOutput("Loading data: %s\n", file)
	return internal.ReadFile(file)
}
