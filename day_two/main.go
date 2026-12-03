package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
)

var pattern = map[rune]int{ 
	'r': 6, 
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

type branchResult struct {
	highestDist int
	route string
}

type record struct {
	dist int
	thisC rune
	prevBest rune
}

type routeNode struct {
	colorRecords []record
}

func calcDistTraveled(input []rune) int {
	// start at r which is 0
	currIdx := 'r'
	distanceTraveled := 0
	for _, c := range input {
		if c == currIdx {
			distanceTraveled += 6
			continue
		} else {
			// go's % is truncated int division remainder. not true modulo, hence + 7 
			// which is to force the range from -6, 6 to 1, 13 which %7 yields correct
			// fmt.Println((pattern[c] - pattern[currIdx] + 7) % 7)
			dist := (pattern[c] - pattern[currIdx] + 6) % 6
			distanceTraveled += dist
			currIdx = c
			continue
		}
	}
	return distanceTraveled
}

func getOptimizeDist(input []rune) int {
	slices.SortFunc(input, func(a, b rune) int {
		return cmp.Compare(pattern[b], pattern[a])
	})
	return calcDistTraveled(input)
}

func main() {
	file, err := os.OpenFile("input.txt", os.O_RDONLY, 0444)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var input []rune = make([]rune, 0, 2048)
	for scanner.Scan() {
		input = append(input, []rune(scanner.Text())...)
	}

	fmt.Println(calcDistTraveled(input))
	fmt.Println(getOptimizeDist(input))

}
