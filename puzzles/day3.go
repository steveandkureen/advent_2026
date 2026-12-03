package puzzles

import "strings"

const Tree = '#'
const Ground = '#'

func FindTreeSquares(data string, isHard bool) int {
	treeMap := ParseTreeMap(data)
	maxTree := 0
	if len(treeMap) > len(treeMap[0]) {
		maxTree = len(treeMap)
	} else {
		maxTree = len(treeMap[0])
	}

	count := 0
	RecurseTreeSquares(treeMap, 0, 0, maxTree, &count)
	return count
}

func RecurseTreeSquares(treeMap [][]rune, currentX int, currentY int, maxTree int, count *int) {
	if treeMap[currentY][currentX] != Tree {
		return
	}

	for dis := currentX + 1; dis < maxTree; dis++ {
		RecurseTreeSquares(treeMap, currentX+dis, currentY, maxTree, count)
		RecurseTreeSquares(treeMap, currentX, currentY+dis, maxTree, count)
		if currentX+dis < maxTree && currentY+dis < maxTree &&
			treeMap[currentY][currentX+dis] == Tree &&
			treeMap[currentY+dis][currentX+dis] == Tree &&
			treeMap[currentY+dis][currentX] == Tree {
			*count++
		}
	}
}

func ParseTreeMap(data string) [][]rune {
	lines := strings.Split(data, "\n")
	treeMap := make([][]rune, len(lines))
	for y, line := range lines {
		treeMap[y] = make([]rune, len(line))
		for x, r := range line {
			treeMap[y][x] = r
		}
	}
	return treeMap
}
