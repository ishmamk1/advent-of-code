package main

import (
	"fmt"
	"os"
	"strings"
)

// Part 1
func calculateDistance(input *string) int {
	moves := strings.TrimSpace(*input)

	distance := 0
	curr_rune := 'r'
	roygbv_len := 6
	idx_map := map[rune]int{'r': 0, 'o': 1, 'y':2, 'g': 3, 'b': 4, 'v': 5}

	for _, c := range moves {
		if idx_map[curr_rune] < idx_map[c] {
			distance += idx_map[c] - idx_map[curr_rune]
		} else {
			distance += (roygbv_len - idx_map[curr_rune] + idx_map[c])
		}
		curr_rune = c
	}
	return distance
}

// Part 2
func createOptimalProgram(input *string) string {
	moves := strings.TrimSpace(*input)

	optimal_program := ""
	curr_rune := 'r'
	total_moves := len(moves)
	roygbv_len := 6

	idx_map := map[rune]int{'r': 0, 'o': 1, 'y':2, 'g': 3, 'b': 4, 'v': 5}
	count_map := make(map[rune]int)

	for _, c := range moves {
		count_map[c]++
	}
	
	for total_moves > 0 {
		nxt_rune := curr_rune
		distance := 0
		max_farthest := 0

		for r, _ := range count_map {
			if idx_map[curr_rune] < idx_map[r] {
				distance = idx_map[r] - idx_map[curr_rune]
			} else {
				distance = (roygbv_len - idx_map[curr_rune] + idx_map[r])
			}
			if distance > max_farthest {
				max_farthest = distance
				nxt_rune = r
			}
		}
		rune_count := count_map[nxt_rune]
		optimal_program += strings.Repeat(string(nxt_rune), rune_count)
		total_moves -= rune_count
		delete(count_map, nxt_rune)
	}
	return optimal_program
}

func main() {
	data, err := os.ReadFile("day02/input.txt")

	if err != nil {
		panic(err)
	}
	input := string(data)
	distance := calculateDistance(&input)

	fmt.Println(distance)
	optimal_program := createOptimalProgram(&input)
	fmt.Println(calculateDistance(&optimal_program))
}