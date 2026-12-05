package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) enqueue(item T) {
	q.items = append(q.items, item)
}

func (q *Queue[T]) isEmpty() bool {
	return len(q.items) == 0
}

func (q *Queue[T]) dequeue() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	item := q.items[0]
	q.items[0] = zero
	q.items = q.items[1:]
	return item, true
}

func readButtons() []string {
	scanner := bufio.NewScanner(os.Stdin)
	var line string
	if scanner.Scan() {
		line = scanner.Text()
	}

	buttons := strings.SplitAfter(line, "]")
	buttons = buttons[:len(buttons)-1]
	for i, b := range buttons {
		b = strings.TrimSpace(b)
		buttons[i] = b[1 : len(b)-1]

	}
	return buttons
}

type State struct {
	val   string
	level int
}

func transition(val string, button string) string {
	inputNumber, _ := strconv.Atoi(val)

	if button == "bksp" {
		return fmt.Sprintf("%d", inputNumber/10)
	}
	if button == "oct" {
		return fmt.Sprintf("%o", inputNumber)
	}

	if button[0] == '*' {
		multiplier, _ := strconv.Atoi(button[1:])
		return fmt.Sprintf("%d", inputNumber*multiplier)
	}

	if button[0] == '/' {
		divider, _ := strconv.Atoi(button[1:])
		return fmt.Sprintf("%d", inputNumber/divider)
	}

	if strings.Contains(button, "->") {
		m := strings.Split(button, "->")
		from := strings.TrimSpace(m[0])
		to := strings.TrimSpace(m[1])
		return strings.ReplaceAll(val, from, to)
	}
	if inputNumber == 0 {
		return button
	} else {
		return val + button
	}
}

func ans1(buttons []string) int {
	start := State{"0", 0}
	queue := Queue[State]{}
	queue.enqueue(start)

	seen := make(map[int]struct{})
	result := 0

	for !queue.isEmpty() {
		state, _ := queue.dequeue()
		for _, button := range buttons {
			newVal := transition(state.val, button)
			newNumber, _ := strconv.Atoi(newVal)
			_, exists := seen[newNumber]
			if !exists {
				result += newNumber
				seen[newNumber] = struct{}{}
				if state.level < 2 {
					queue.enqueue(State{newVal, state.level + 1})
				}
			}
		}
	}
	return result
}

func ans2(buttons []string) int {
	start := State{"0", 0}
	queue := Queue[State]{}
	queue.enqueue(start)

	seen := make(map[int]struct{})
	result := 0

	for !queue.isEmpty() {
		state, _ := queue.dequeue()
		for _, button := range buttons {
			newVal := transition(state.val, button)
			newNumber, _ := strconv.Atoi(newVal)
			_, exists := seen[newNumber]
			if !exists {
				if len(newVal) <= 4 {
					result += newNumber
					queue.enqueue(State{newVal, state.level + 1})
				}
				seen[newNumber] = struct{}{}
			}
		}
	}
	return result
}

func main() {
	buttons := readButtons()
	fmt.Printf("Answer 1 : %d\n", ans1(buttons))
	fmt.Printf("Answer 2 : %d\n", ans2(buttons))
}
