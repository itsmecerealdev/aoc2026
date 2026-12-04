package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	tree = '#'
	ground = '.'
)

type vector struct {
	dx int
	dy int
}

func (v vector)OOB(maxRow, maxCol int) bool {
	return v.dx < 0 || v.dy < 0 || v.dx >= maxCol || v.dy >= maxRow
}

func (v vector)GetPerpendicular() vector {
	return vector{
		dx: v.dy,
		dy: -v.dx,
	}
}

func (v vector)Add(x, y int) vector {
	return vector{
		dx: v.dx + x,
		dy: v.dy + y,
	}
}

func (v vector)AddV(other vector) vector {
	return vector{
		dx: v.dx + other.dx,
		dy: v.dy + other.dy,
	}
}

func main() {
	file, err := os.OpenFile("input.txt", os.O_RDONLY, 0777)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer file.Close()

	buf := make([][]rune, 0)

	scanner := bufio.NewScanner(file) 

	for scanner.Scan() {
		buf = append(buf, []rune(scanner.Text()))
	}
	count := 0
	for y, line := range buf {
		for x, c := range line {
			if c == tree {
				v := vector{}
				for v.dx = 1; v.dx < len(buf[0]) - x; v.dx++ {
					for v.dy = range len(buf) - y {
						p := v.Add(x, y) 
						v2 := v.GetPerpendicular()
						p2 := p.AddV(v2)
						v3 := v2.GetPerpendicular()
						p3 := p2.AddV(v3)

						if p2.OOB(len(buf), len(buf[0])) || p3.OOB(len(buf), len(buf[0])) {
							continue
						}
						if buf[p.dy][p.dx] == tree && buf[p2.dy][p2.dx] == tree && buf[p3.dy][p3.dx] == tree {
							count++
						}
					}
				}
			}
		}
	}
	fmt.Println(count)
}
