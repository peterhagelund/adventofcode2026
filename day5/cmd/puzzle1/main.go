package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	text := scanner.Text()
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	// text = "[9] [*9] [/2] [1->9] [oct] [bksp]"
	buttons := make([][]rune, 0)
	for part := range strings.SplitSeq(text, " ") {
		button := strings.Trim(part, "[]")
		buttons = append(buttons, []rune(button))
	}
	values := make(map[int]bool)
	values[0] = true
	combination := make([][]rune, 0)
	buttonPressValues(buttons, values, combination)
	answer := 0
	for v := range maps.Keys(values) {
		answer += v
	}
	fmt.Printf("answer = %d\n", answer)
}

func buttonPressValues(buttons [][]rune, values map[int]bool, current [][]rune) {
	for _, button := range buttons {
		combination := make([][]rune, len(current))
		copy(combination, current)
		combination = append(combination, button)
		value := handleCombination(combination)
		values[value] = true
		if len(combination) < 3 {
			buttonPressValues(buttons, values, combination)
		}
	}
}

func handleCombination(combination [][]rune) int {
	value := 0
	for _, button := range combination {
		if len(button) == 1 {
			value = digit(value, button[0])
		} else if button[0] == '*' {
			value = multiply(value, button[1])
		} else if button[0] == '/' {
			value = divide(value, button[1])
		} else if len(button) == 4 && button[1] == '-' && button[2] == '>' {
			value = replace(value, button[0], button[3])
		} else if len(button) == 3 && button[0] == 'o' {
			value = oct(value)
		} else if len(button) == 4 && button[0] == 'b' {
			value = bksp(value)
		} else {
			log.Fatal(fmt.Errorf("unknown button: '%v'", button))
		}
	}
	return value
}

func digit(value int, d rune) int {
	return value*10 + int(d-'0')
}

func multiply(value int, d rune) int {
	return value * int(d-'0')
}

func divide(value int, d rune) int {
	return value / int(d-'0')
}

func replace(value int, old, new rune) int {
	display := strings.ReplaceAll(fmt.Sprintf("%d", value), string(old), string(new))
	value, err := strconv.Atoi(display)
	if err != nil {
		log.Fatal(err)
	}
	return value
}

func oct(value int) int {
	display := strconv.FormatInt(int64(value), 8)
	value, err := strconv.Atoi(display)
	if err != nil {
		log.Fatal(err)
	}
	return value
}

func bksp(value int) int {
	return value / 10
}
