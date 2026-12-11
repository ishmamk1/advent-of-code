package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Part 1
func multiplyTopThreeCommonValues(input *string) int {
	count := make(map[int]int)

	for _, number_str := range strings.Split(strings.TrimSpace(*input), "\n") {
		number, err := strconv.Atoi(number_str)

		if err != nil {
			panic(err)
		}
		count[number]++
	}

	count[-1] = -1

	first := -1
	second := -1
	third := -1

	for n, c := range count {
		if c > count[first] {
			third = second
			second = first
			first = n
		} else if c > count[second] {
			third = second
			second = n
		} else if c > count[third] {
			third = n
		}
	}
	return first * second * third
}

// Part 2
func multiplyBottomThreeCommonValues(input *string) int {
	count := make(map[int]int)

	for _, number_str := range strings.Split(strings.TrimSpace(*input), "\n") {
		number, err := strconv.Atoi(number_str)

		if err != nil {
			panic(err)
		}
		count[number]++
	}

	count[-1] = 1000000000000 // arbitrary large value

	first := -1
	second := -1
	third := -1

	for n, c := range count {
		if c < count[first] {
			third = second
			second = first
			first = n
		} else if c < count[second] {
			third = second
			second = n
		} else if c < count[third] {
			third = n
		}
	}
	return first * second * third
}

func main() {
	data, err := os.ReadFile("day01/input.txt")

	if err != nil {
		panic(err)
	}
	input := string(data)
	fmt.Println(multiplyTopThreeCommonValues(&input))
	fmt.Println(multiplyBottomThreeCommonValues(&input))
}