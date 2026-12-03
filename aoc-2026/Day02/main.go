package main

import "fmt"

func main() {

	inputFile, _ := inputFlags()
	puzzleInput, _ := readFile(inputFile)
	program := ParseCharacterLine(puzzleInput[0])
	//standardPattern := []string{"r", "o", "y", "g", "b", "v"}
	patternMap := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}

	//Part 1
	var totalMoves int
	previousPos := patternMap["r"]

	for _, character := range program {
		currentPos := patternMap[character]

		moves := (currentPos - previousPos + len(patternMap)) % len(patternMap)

		if moves == 0 {
			moves = len(patternMap)
		}

		totalMoves += moves
		previousPos = currentPos
	}

	currentPos := patternMap["r"]
	p2Total := 0
	counts := make(map[string]int)

	for _, color := range program {
		counts[color]++
	}

	for remaining := len(program); remaining > 0; remaining-- {
		bestColor := ""
		bestDistance := -1

		for color, count := range counts {
			if count == 0 {
				continue
			}

			nextPos := patternMap[color]

			distance := (nextPos - currentPos + 6) % 6

			if distance == 0 {
				distance = 6
			}

			if distance > bestDistance {
				bestDistance = distance
				bestColor = color
			}
		}

		p2Total += bestDistance
		currentPos = patternMap[bestColor]
		counts[bestColor]--
	}

	fmt.Println("Part 1:", totalMoves)
	fmt.Println("Part 2 =", p2Total)
}
