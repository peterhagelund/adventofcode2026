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
	buttons := make([][]rune, 0)
	for part := range strings.SplitSeq(text, " ") {
		button := strings.Trim(part, "[]")
		buttons = append(buttons, []rune(button))
	}
	values := make(map[int]bool)
	values[0] = true
	pressButtons(buttons, values, 0)
	answer := 0
	for v := range maps.Keys(values) {
		answer += v
	}
	fmt.Printf("answer = %d\n", answer)
}

func pressButtons(buttons [][]rune, values map[int]bool, value int) {
	for _, button := range buttons {
		newValue := 0
		overflow := false
		if len(button) == 1 {
			newValue, overflow = digit(value, button[0])
		} else if button[0] == '*' {
			newValue, overflow = multiply(value, button[1])
		} else if button[0] == '/' {
			newValue, overflow = divide(value, button[1])
		} else if len(button) == 4 && button[1] == '-' && button[2] == '>' {
			newValue, overflow = replace(value, button[0], button[3])
		} else if len(button) == 3 && button[0] == 'o' {
			newValue, overflow = oct(value)
		} else if len(button) == 4 && button[0] == 'b' {
			newValue, overflow = bksp(value)
		} else {
			log.Fatal(fmt.Errorf("unknown button: '%v'", button))
		}
		if overflow {
			continue
		}
		if values[newValue] {
			continue
		}
		values[newValue] = true
		pressButtons(buttons, values, newValue)
	}
}

func digit(value int, d rune) (int, bool) {
	newValue := value*10 + int(d-'0')
	if newValue < 10000 {
		return newValue, false
	}
	return value, true
}

func multiply(value int, d rune) (int, bool) {
	newValue := value * int(d-'0')
	if newValue < 10000 {
		return newValue, false
	}
	return value, true
}

func divide(value int, d rune) (int, bool) {
	return value / int(d-'0'), false
}

func replace(value int, old, new rune) (int, bool) {
	display := strings.ReplaceAll(fmt.Sprintf("%d", value), string(old), string(new))
	value, err := strconv.Atoi(display)
	if err != nil {
		log.Fatal(err)
	}
	return value, false
}

func oct(value int) (int, bool) {
	display := strconv.FormatInt(int64(value), 8)
	newValue, err := strconv.Atoi(display)
	if err != nil {
		log.Fatal(err)
	}
	if newValue < 10000 {
		return newValue, false
	}
	return value, true
}

func bksp(value int) (int, bool) {
	return value / 10, false
}
