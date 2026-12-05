package main

import "fmt"

type Stack struct {
	items []int
}

func (s *Stack) Empty() bool {
	if len(s.items) == 0 {
		return true
	}

	return false
}

func (s *Stack) Push(data int) {
	s.items = append(s.items, data)
}

func (s *Stack) Pop() {
	if s.Empty() {
		return
	}

	s.items = s.items[:len(s.items)-1]
}

func (s *Stack) Top() (int, error) {
	if s.Empty() {
		return 0, fmt.Errorf("stack is empty")
	}

	return s.items[len(s.items)-1], nil
}
