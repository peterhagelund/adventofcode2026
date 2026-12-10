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
	buttons := make([]string, 0)
	for part := range strings.SplitSeq(text, " ") {
		button := strings.Trim(part, "[]")
		buttons = append(buttons, button)
	}
	values := make(map[string]bool)
	values["0"] = true
	for presses := 1; presses <= 3; presses++ {
		buttonPressValues(buttons, values, presses)
	}
	answer := 0
	for k := range maps.Keys(values) {
		value, err := strconv.Atoi(k)
		if err != nil {
			log.Fatal(err)
		}
		answer += value
	}
	fmt.Printf("answer = %d\n", answer)
}

func buttonPressValues(buttons []string, values map[string]bool, presses int) {
	combinations := buttonPressCombinations(buttons, presses)
	for _, combination := range combinations {
		display := "0"
		for _, button := range combination {
			runes := []rune(button)
			if len(button) == 1 {
				display = digit(display, runes[0])
			} else if runes[0] == '*' {
				display = multiply(display, runes[1])
			} else if runes[0] == '/' {
				display = divide(display, runes[1])
			} else if len(button) == 4 && runes[1] == '-' && runes[2] == '>' {
				display = replace(display, runes[0], runes[3])
			} else if button == "oct" {
				display = oct(display)
			} else if button == "bksp" {
				display = bksp(display)
			}
		}
		values[display] = true
	}
}

func digit(display string, d rune) string {
	if display == "0" {
		return string([]rune{d})
	}
	return fmt.Sprintf("%s%c", display, d)
}

func multiply(display string, d rune) string {
	value, err := strconv.Atoi(display)
	if err != nil {
		log.Fatal(err)
	}
	value = value * int(d-'0')
	return fmt.Sprintf("%d", value)
}

func divide(display string, d rune) string {
	value, err := strconv.Atoi(display)
	if err != nil {
		log.Fatal(err)
	}
	value = value / int(d-'0')
	return fmt.Sprintf("%d", value)
}

func replace(display string, old, new rune) string {
	return strings.ReplaceAll(display, string(old), string(new))
}

func oct(display string) string {
	value, err := strconv.Atoi(display)
	if err != nil {
		log.Fatal(err)
	}
	return strconv.FormatInt(int64(value), 8)
}

func bksp(display string) string {
	if len(display) == 1 {
		return "0"
	}
	runes := []rune(display)
	return string(runes[:len(runes)-1])
}

func buttonPressCombinations(buttons []string, presses int) [][]string {
	var result [][]string
	var current []string

	var add func()
	add = func() {
		if len(current) == presses {
			combo := make([]string, presses)
			copy(combo, current)
			result = append(result, combo)
			return
		}

		for i := range len(buttons) {
			current = append(current, buttons[i])
			add()
			current = current[:len(current)-1]
		}
	}
	add()
	return result
}
