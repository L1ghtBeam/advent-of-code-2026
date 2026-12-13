package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"io"
	"os"
	"strconv"
)

type ItemCount struct{ Item, Count int }

// heap for items with an integer count, sort as a max heap
type CountHeap []ItemCount

func (h CountHeap) Len() int { return len(h) }

// reversed since we want a max heap
func (h CountHeap) Less(i, j int) bool { return h[i].Count > h[j].Count }
func (h CountHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *CountHeap) Push(x any) {
	*h = append(*h, x.(ItemCount))
}

func (h *CountHeap) Pop() any {
	slice := *h
	n := len(slice)
	val := slice[n-1]
	*h = slice[0 : n-1]
	return val
}

func solve(r io.Reader, w io.Writer) error {
	counts := make(map[int]int)

	// read in the counts
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return err
		}
		counts[id] = 1 + counts[id]
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	// make a heap
	var h CountHeap
	for item, count := range counts {
		h = append(h, ItemCount{Item: item, Count: count})
	}
	heap.Init(&h)

	// answer is top 3 IDs (by count) multiplied by 3
	ans := 1
	for range 3 {
		ans *= heap.Pop(&h).(ItemCount).Item
	}
	fmt.Fprintln(w, ans)
	return nil
}

func main() {
	err := solve(os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
