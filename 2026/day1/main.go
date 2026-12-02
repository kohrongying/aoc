package main

import (
	"bufio"
	"container/heap"
	"os"
	"strconv"
	"strings"
)

// MaxHeap is a max-heap of strings (freq:key)
type MaxHeap []string

func (h MaxHeap) Len() int {
	return len(h)
}

func (h MaxHeap) Less(i, j int) bool {
	freq1 := strings.Split(h[i], ":")[0]
	freq2 := strings.Split(h[j], ":")[0]
	return freq1 > freq2
}

func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MaxHeap) Push(x interface{}) {
	*h = append(*h, x.(string))
}

func (h *MaxHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func main() {
	// solve1()
	solve2()
}

func readInput() ([]string, error) {
	// Read the input file and return the lines
	file, err := os.Open("day1/input.txt")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func buildHeap() *MaxHeap {
	lines, err := readInput()
	if err != nil {
		panic(err)
	}

	dict := make(map[string]int)
	for _, line := range lines {
		if count, ok := dict[line]; ok {
			dict[line] = count + 1
		} else {
			dict[line] = 1
		}
	}

	h := &MaxHeap{}
	heap.Init(h)

	for key, value := range dict {
		heap.Push(h, strconv.Itoa(value)+":"+key)
	}

	return h
}

func solve1() {

	h := buildHeap()

	TOP_COUNT := 3
	result := 1

	for i := 0; i < TOP_COUNT && h.Len() > 0; i++ {
		item := heap.Pop(h).(string)
		key := strings.Split(item, ":")[1]
		num, err := strconv.Atoi(key)
		if err != nil {
			panic(err)
		}
		result *= num
	}

	println(result)
}

func solve2() {
	h := buildHeap()
	BOTTOM_COUNT := 3
	result := 1

	for h.Len() > 0 {
		item := heap.Pop(h).(string)
		if h.Len() >= BOTTOM_COUNT {
			continue
		}
		key := strings.Split(item, ":")[1]
		num, err := strconv.Atoi(key)
		if err != nil {
			panic(err)
		}
		result *= num
	}
	println(result)

}
