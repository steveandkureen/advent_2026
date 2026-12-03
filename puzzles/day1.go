package puzzles

import (
	"strings"

	"steveandkureen/advent_2026/internal"
)

func FindCommonIds(data string, isHard bool) int {
	ids, err := ParseCommonIdsData(data, isHard)
	if err != nil {
		internal.LogOutput("Failed to load data")
	}

	idCounts := make([]int, 1000)

	for _, id := range ids {
		idCounts[id] += 1
	}

	result := 0
	if !isHard {
		result = FindPart1(idCounts)
	} else {
		result = FindPart2(idCounts)
	}

	return result
}

func FindPart1(idCounts []int) int {
	winners := make([]int, 3)

	for i, id := range idCounts {
		if id > idCounts[winners[0]] {
			winners[2] = winners[1]
			winners[1] = winners[0]
			winners[0] = i
			continue
		} else if id > idCounts[winners[1]] {
			winners[2] = winners[1]
			winners[1] = i
			continue
		} else if id > idCounts[winners[2]] {
			winners[2] = i
			continue
		}
	}
	return winners[0] * winners[1] * winners[2]
}

func FindPart2(idCounts []int) int {
	winners := make([]int, 3)
	winners[0] = len(idCounts) - 1
	winners[1] = len(idCounts) - 1
	winners[2] = len(idCounts) - 1

	for i, id := range idCounts {
		if id == 0 {
			continue
		} else if id < idCounts[winners[0]] {
			winners[2] = winners[1]
			winners[1] = winners[0]
			winners[0] = i
			continue
		} else if id < idCounts[winners[1]] {
			winners[2] = winners[1]
			winners[1] = i
			continue
		} else if id < idCounts[winners[2]] {
			winners[2] = i
			continue
		}
	}
	return winners[0] * winners[1] * winners[2]
}

func ParseCommonIdsData(data string, isHard bool) ([]int, error) {
	lines := strings.Split(data, "\n")
	ids := make([]int, len(lines))
	for i, line := range lines {
		newVal := 0
		for _, c := range line {
			newVal = newVal*10 + int(c-'0')
		}
		ids[i] = newVal
	}
	return ids, nil
}
