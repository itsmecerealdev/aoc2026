package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type entry struct {
	key int
	val int
}

func parseFile(file *os.File) []int {
	retBuf := make([]int, 0 ,2048) 

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		tmp, err := strconv.ParseInt(scanner.Text(), 10, 32)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}
		retBuf = append(retBuf, int(tmp))
	}

	return retBuf
}

func get3Frequent(counts map[int]int, max bool) []int {
	if len(counts) < 3 { return nil }
	items := make([]entry, 0, len(counts))
	for k, v := range counts {
		items = append(items, entry{ key: k, val: v, })
	}
	sort.Slice(items, func(i, j int) bool {
		if max {
			return items[i].val > items[j].val
		} else {
			return items[i].val < items[j].val
		}
	})
	limit := min(3, len(items))
	retVal := make([]int, limit)
	for i := range limit {
		retVal[i] = items[i].key
	}
	return retVal 
}

func main() {
	counts := make(map[int]int)
	file, err := os.OpenFile("input.txt",os.O_RDONLY, 0444)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer file.Close()

	buf := parseFile(file)

	for _, num := range buf {
		counts[num]++
		// fmt.Printf("%d ", num)
		// fmt.Println(counts[num])
	}
	mostFrequent := get3Frequent(counts, true)
	leastFrequent := get3Frequent(counts, false)
	fmt.Println(mostFrequent)
	fmt.Println(leastFrequent)
	fmt.Println(mostFrequent[0] * mostFrequent[1] * mostFrequent[2])
	fmt.Println(leastFrequent[0] * leastFrequent[1] * leastFrequent[2])
}
