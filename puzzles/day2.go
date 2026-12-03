package puzzles

func RunRobotProgram(data string, isHard bool) int {
	path := make(map[rune]int)
	path['r'] = 0
	path['o'] = 1
	path['y'] = 2
	path['g'] = 3
	path['b'] = 4
	path['v'] = 5

	if !isHard {
		return RobotPart1(data, path)
	} else {
		return RobotPart2(data, path)
	}
}

func RobotPart1(data string, path map[rune]int) int {
	current := 0
	distance := 0
	for _, pos := range data {
		newPos := path[pos]

		if newPos > current {
			distance += newPos - current
		} else if newPos < current {
			distance += len(path) - current + newPos
		} else {
			distance += len(path)
		}
		current = newPos
	}
	return distance
}

func RobotPart2(data string, path map[rune]int) int {

	newProgram := make([]int, 6)
	for _, r := range data {
		newProgram[path[r]] += 1
	}

	distance := (newProgram[0]) * 6
	skipCount := 0
	for i := len(newProgram) - 1; i > 0; i-- {
		if newProgram[i] == 0 {
			skipCount += 1
			continue
		}
		firstStep := 5 - skipCount
		distance += firstStep + ((newProgram[i] - 1) * 6)
		skipCount = 0
	}

	return distance
}
