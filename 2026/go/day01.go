package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strconv"
)

type ID struct {
	Val 	int
	Count 	int
}

type IDHeap []*ID

func (h IDHeap) Len() int           { return len(h) }
func (h IDHeap) Less(i, j int) bool { return h[i].Count > h[j].Count }
func (h IDHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IDHeap) Push(x any) {
	*h = append(*h, x.(*ID))
}

func (h *IDHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func main() {
	args := os.Args[1:]
	filePath := args[0]
	counts := make(map[int]int)

	f, err := os.Open(filePath)
	if err != nil {
		fmt.Println("No file path")
		return
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		num, numErr := strconv.Atoi(scanner.Text())
		if numErr != nil {
			fmt.Fprintln(os.Stderr, "err converting line to int")
			return
		}
		counts[num] = counts[num] + 1
	}
	if err:= scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "err reading file")
	}

	h := make(IDHeap, len(counts))
	i := 0
	for id, count := range counts {
		h[i] = &ID{Val: id, Count: count}
		i++
	}
	heap.Init(&h)
	res := heap.Pop(&h).(*ID).Val * heap.Pop(&h).(*ID).Val * heap.Pop(&h).(*ID).Val
	fmt.Printf("%d\n", res)
}
