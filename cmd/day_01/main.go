package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type id_freq struct {
	id        int
	frequency int
}

type id_list []id_freq

func (i id_list) Len() int {
	return len(i)
}

func (i id_list) Less(a, b int) bool {
	return i[a].frequency > i[b].frequency
}

func (i id_list) Swap(a, b int) {
	i[a], i[b] = i[b], i[a]
}

func (i *id_list) add(a id_freq) {
	*i = append(*i, a)
}

func (i id_list) top_n_multipied(n int) int {
	// fmt.Println("top n start")
	ret := 1
	for j := 0; j < n; j++ {
		ret *= i[j].id
		// fmt.Println(i[j].id)
	}
	return ret
}

func (i id_list) bottom_n_multiplied(n int) int {
	ret := 1
	for j := i.Len() - n; j < i.Len(); j++ {
		ret *= i[j].id
	}
	return ret
}

const INPUT_FILE_NAME = "./cmd/day_01/input.txt"

// Part 1 task: multiply the 3 most common ids together and print the output
// Part 2 task: multiply the 3 most uncommon ids together and print the output
// run from root directory with `go run ./cmd/day_01/`
func main() {
	data, err := os.ReadFile(INPUT_FILE_NAME)
	if err != nil {
		panic(err)
	}
	nums := strings.Fields(string(data))
	num_map := make(map[string]int)
	for _, e := range nums {
		num_map[e] += 1
	}
	ids := &id_list{}
	for k, v := range num_map {
		curr_id, _ := strconv.Atoi(k)
		ids.add(id_freq{curr_id, v})
	}
	sort.Sort(ids) // nLog(n)
	fmt.Println("Part 1 Answer: ", ids.top_n_multipied(3))
	fmt.Println("Part 2 Answer: ", ids.bottom_n_multiplied(3))
}
