package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Part 1
func parseAndAddConnections(input *string) map[int][]int {
	connections := map[int][]int{}
	for _, line := range strings.Split(strings.TrimSpace(*input), "\n") {
		left, right, _ := strings.Cut(line, "-")
		
		node_1, _ := strconv.Atoi(left)

		for _, part := range strings.Split(right, ",") {
			node_2, _ := strconv.Atoi(part)
			connections[node_1] = append(connections[node_1], node_2)
			connections[node_2] = append(connections[node_2], node_1)
		}	
	}
	return connections
}

func findMiddleNode(input *string) int {
	connections := parseAndAddConnections(input)

	queue := []int{}
	seen := map[int]bool{}

	for src, dest_list := range connections {
		if len(dest_list) == 2 {
			queue = append(queue, src)
			seen[src] = true
		}
	}

	result := -1

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		result = node

		for _, dest := range connections[node] {
			if !seen[dest] {
				queue = append(queue, dest)
				seen[dest] = true
			}
		}
	}
	return result
}

func main() {
	data, err := os.ReadFile("day06/input.txt")

	if err != nil {
		panic(err)
	}
	input := string(data)
	fmt.Println(findMiddleNode(&input))

}