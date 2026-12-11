package main

import (
	"fmt"
	"os"
	"strings"
)

type Point struct {
	r, c int
}

// Part 1 

func loadGrid(input *string) [][]rune {
	result := [][]rune{}
	lines := strings.Split(strings.TrimSpace(*input), "\n")

	for _, line := range lines {
		result = append(result, []rune(line))
	}
	return result
}

func findSquares(grid *[][]rune) int {
	rows := len(*grid)
	if rows == 0 {
		return 0
	}

	cols := len((*grid)[0])
	if cols == 0 {
		return 0
	}

	result := 0

	for r := 0; r < rows; r++ {
		for lc := 0; lc < cols; lc++ {
			for rc := lc + 1; rc < cols; rc++ {
				if (*grid)[r][lc] == '#' && (*grid)[r][rc] == '#' {
					side_length := rc - lc
					bottom_row := r + side_length
					if bottom_row < rows {
						bottom_left := (*grid)[bottom_row][lc]
						bottom_right := (*grid)[bottom_row][rc]
					
						if bottom_left == '#' && bottom_right == '#' {
							result++
						}
					} 
				}
			}
		}
	}
	return result
}

// Part 2

func isValidTree(grid *[][]rune, r int, c int) bool {
	if !(0 <= r && r < len(*grid)) {
		return false
	}
	if !(0 <= c && c < len((*grid)[0])) {
		return false
	}
	return (*grid)[r][c] == '#'
}

func findRotatedSquares(grid *[][]rune) int {
	rows := len(*grid)
	if rows == 0 {
		return 0
	}

	cols := len((*grid)[0])
	if cols == 0 {
		return 0
	}

	result := 0
	trees_set := map[Point]bool{}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if (*grid)[r][c] == '#' {
				point := Point{r, c}
				trees_set[point] = true
			}
		}
	}

	for point1, _ := range trees_set {
		for point2, _ := range trees_set {
			if point1 == point2 {
				continue
			}
			v := Point{point2.r - point1.r, point2.c - point1.c}

			if isValidTree(grid, point1.r - v.c, point1.c + v.r) && 
				isValidTree(grid, point2.r - v.c, point2.c + v.r) {
					result++
				}
		}
	}
	// Divide by 4 to avoid same square being counted 4 times
	return result / 4
}

func main() {
	data, err := os.ReadFile("day03/input.txt")

	if err != nil {
		panic(err)
	}
	input := string(data)
	grid := loadGrid(&input)
	fmt.Println(findRotatedSquares(&grid))
}