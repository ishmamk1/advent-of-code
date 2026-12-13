package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type QueueValue struct {
	button string
	value int
	sequence int
}

// Part 1
func updateValue(button *string, curr_value int) int {
	if *button == "[oct]" {
		new_value, _ := strconv.Atoi(strconv.FormatInt(int64(curr_value), 8))
		return new_value
	} else if *button == "[bksp]" {
		return curr_value / 10
	} else if (*button)[1] == '*' {
		multiplier := 0
		for _, digit := range (*button)[2:len(*button)-1] {
			multiplier *= 10
			multiplier += int(digit - '0')
		}
		new_value := curr_value * multiplier
		return new_value
	} else if (*button)[1] == '/' {
		divisor := 0
		for _, digit := range (*button)[2:len(*button)-1] {
			divisor *= 10
			divisor += int(digit - '0')
		}
		new_value := curr_value / divisor
		return new_value
	} else if len(*button) > 5 && (*button)[2:4] == "->" {
		original := (*button)[1]
		swapTo := (*button)[4]
		
		new_value := 0
		for _, digit := range strconv.Itoa(curr_value) {
			new_value *= 10
			if digit == rune(original) {
				new_value += int(swapTo - '0')
			} else {
				new_value += int(digit - '0')
			}
		}
		return new_value

	} else {
		value := 0
		for _, digit := range (*button)[1:len(*button)-1] {
			value *= 10
			value += int(digit - '0')
		}
		curr_value *= 10
		curr_value += value

		return curr_value
	}
}

func buttonPathSum(input *string) int {
	unique_vals := map[int]bool{}
	buttons := strings.Fields(*input)

	queue := []QueueValue{}

	for _, button := range buttons {
		qv := QueueValue{button, 0, 1}
		queue = append(queue, qv)
	}

	for len(queue) > 0 {
		qv := queue[0]
		queue = queue[1:]

		qv.value = updateValue(&qv.button, qv.value)
		unique_vals[qv.value] = true

		if qv.sequence == 3 {
			continue
		}

		qv.sequence++
		for _, button := range buttons {
			qv.button = button
			queue = append(queue, qv)
		}
	}

	result := 0
	for key := range unique_vals {
		result += key
	} 
	return result
}

// Part 2

func newButtonPathSums(input *string) int {
	unique_vals := map[int]bool{}
	unique_vals[0] = true

	buttons := strings.Fields(*input)
	queue := []QueueValue{}

	for _, button := range buttons {
		qv := QueueValue{button, 0, 1}
		queue = append(queue, qv)
	}

	for len(queue) > 0 {
		qv := queue[0]
		queue = queue[1:]

		qv.value = updateValue(&qv.button, qv.value)
		
		if unique_vals[qv.value] || qv.value > 9999 {
			continue
		}
		unique_vals[qv.value] = true

		qv.sequence++
		for _, button := range buttons {
			qv.button = button
			queue = append(queue, qv)
		}
	}

	result := 0
	for key := range unique_vals {
		result += key
	} 
	return result
}

func main() {
	data, err := os.ReadFile("day05/input.txt")

	if err != nil {
		panic(err)
	}
	input := string(data)
	fmt.Println(buttonPathSum(&input))
	fmt.Println(newButtonPathSums(&input))
}