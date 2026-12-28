package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"unicode"
)

var runeToIdx = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var idxToRune = map[int]rune {
	0: 'r',
	1: 'o',
	2: 'y',
	3: 'g',
	4: 'b',
	5: 'v',
}

func distance(prev, cur rune) int {
	var i, j, diff int
	i = runeToIdx[prev]
	j = runeToIdx[cur]
	diff = j - i
	if diff <= 0 {
		return diff + 6
	}
	return diff
}

func nextMaxDistance(counts map[rune]int, cur rune) int {
	j := runeToIdx[cur]
	i := j
	for {
		ptr := idxToRune[j]
		if counts[ptr] > 0 {
			break
		}
		j = (j + 5) % 6
	}
	if j > i {
		return j + 6
	}
	return j
}

func main() {
	args := os.Args[1:]
	filePath := args[0]

	f, err := os.Open(filePath)
	if err != nil {
		fmt.Println("No file path")
		return
	}

	defer f.Close()

	counts := make(map[rune]int)
	reader := bufio.NewReader(f)
	counts['r'] = 1
	for {
		char, _, err := reader.ReadRune()
		if err != nil || char == unicode.ReplacementChar {
			break
		}
		if unicode.IsSpace(char) {
			continue
		}
		counts[char]++
	}
	if _, err:= f.Seek(0, io.SeekStart); err != nil {
		fmt.Fprintf(os.Stderr, "err resetting file\n")
		return
	}
	reader.Reset(f)
	
	distTraveled := 0
	for {
		char, _, err := reader.ReadRune()
		if err != nil || char == unicode.ReplacementChar {
			break
		}
		if unicode.IsSpace(char) {
			continue
		}
		counts[char] -= 1
		distTraveled += nextMaxDistance(counts, char)
	}
	fmt.Printf("Result: %d\n", distTraveled)
}
