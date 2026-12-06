package main

import "fmt"

type Queue struct {
	items []string
}

func NewQueue() *Queue {
	return &Queue{items: make([]string, 0)}
}

func (q *Queue) Empty() bool {
	return len(q.items) == 0
}

func (q *Queue) Push(data string) {
	q.items = append(q.items, data)
}

func (q *Queue) Pop() (string, error) {
	if q.Empty() {
		return "", fmt.Errorf("queue is empty")
	}

	item := q.items[0]
	q.items = q.items[1:]

	return item, nil
}
