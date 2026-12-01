package main

import (
	"fmt"
	"sort"
)

type entry struct {
	key   int
	count int
}

func main() {
	inputFile, _ := inputFlags()
	puzzleInput, _ := ReadFileAsIntSlice(inputFile)

	counts := make(map[int]int)

	for _, key := range puzzleInput {
		counts[key]++
	}

	entries := make([]entry, 0, len(counts))

	for key, count := range counts {
		entries = append(entries, entry{key, count})
	}

	// Part 1: highest counts first
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].count > entries[j].count
	})

	part1 := 1
	for i := 0; i < 3 && i < len(entries); i++ {
		part1 *= entries[i].key
	}

	// Part 2: lowest counts first
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].count < entries[j].count
	})

	part2 := 1
	for i := 0; i < 3 && i < len(entries); i++ {
		part2 *= entries[i].key
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
