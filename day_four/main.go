package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	anyRune = '?'
)

func isEquiv(pattern, b []rune) bool {
	for i := range pattern {
		if pattern[i] == anyRune {
			pattern[i] = b[i]
			continue
		}
		if b[i] == anyRune {
			continue
		}
		if pattern[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	line, err := os.ReadFile("input3.txt")
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	r := strings.NewReplacer("\r", "", "\n", "", " ", "", "\t", "")
	buf := []rune(r.Replace(string(line)))
	instructionCount := 0
	pattern := make([]rune, len(buf))
	for subDivisionWidth := 6; subDivisionWidth < len(buf); subDivisionWidth++  {
		origSubDiv := buf[:subDivisionWidth]
		copy(pattern, origSubDiv)
		works := true
		for harmFirst := subDivisionWidth; harmFirst < len(buf); harmFirst += subDivisionWidth {
			harmEnd := min(harmFirst + subDivisionWidth, len(buf))
			harmSubDiv := buf[harmFirst:harmEnd]
			if !isEquiv(pattern[:len(harmSubDiv)], harmSubDiv) {
				works = false
				break
			}
		}
		if works {
			instructionCount = subDivisionWidth
			break
		}
	}
	fmt.Println(instructionCount)
}
