package puzzles

import (
	"testing"
)

func TestRobotPart2(t *testing.T) {
	data := "roygbvroygbvroygbv"
	path := make(map[rune]int)
	path['r'] = 0
	path['o'] = 1
	path['y'] = 2
	path['g'] = 3
	path['b'] = 4
	path['v'] = 5

	result := RobotPart2(data, path)
	if result != 103 {
		t.Errorf("result is %d not 103", result)
	}
}
