package main

import (
	"fmt"
	"os"
	"strings"
)

const INPUT_FILE_NAME = "./cmd/day_02/input.txt"

// Part 1 task: determine distances traveled by code
// Part 2 task: rearrage the code and determine the longest distance
// run from root directory with `go run ./cmd/day_02/`

func main() {
	robot_distances := [][]int{
		{6, 1, 2, 3, 4, 5},
		{5, 6, 1, 2, 3, 4},
		{4, 5, 6, 1, 2, 3},
		{3, 4, 5, 6, 1, 2},
		{2, 3, 4, 5, 6, 1},
		{1, 2, 3, 4, 5, 6},
	}
	robot_color_map := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
	data, err := os.ReadFile(INPUT_FILE_NAME)
	if err != nil {
		panic(err)
	}
	code := strings.Fields(string(data))[0]
	distance_travelled := 0
	current_rune := "r"
	for _, c := range code {
		next_rune := string(c)
		distance_travelled += robot_distances[robot_color_map[current_rune]][robot_color_map[next_rune]]
		current_rune = next_rune
	}
	fmt.Println("Part 1 Answer: ", distance_travelled)

	rune_map := make(map[string]int)
	for _, c := range code {
		rune_map[string(c)] += 1
	}
	max_distance_travelled := 0
	current_color := "r"
	num_colors := len(rune_map)
	for range num_colors {
		furthest_distance := 0
		next_color := ""
		for k := range rune_map {
			if a := robot_distances[robot_color_map[current_color]][robot_color_map[k]]; a > furthest_distance {
				furthest_distance = a
				next_color = k
			}
		}
		max_distance_travelled += robot_distances[robot_color_map[current_color]][robot_color_map[next_color]] + (rune_map[next_color]-1)*6
		current_color = next_color
		delete(rune_map, next_color)
	}
	fmt.Println("Part 2 Answer: ", max_distance_travelled)
}
