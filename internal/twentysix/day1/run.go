// Package day1
package day1

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

type List []int

func (l List) MostCommon(n int) []int {
	out := []int{}
	tmp := map[int]int{}
	for _, v := range l {
		tmp[v]++
	}
	keys := []int{}
	for k := range tmp {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return tmp[keys[i]] > tmp[keys[j]]
	})

	for i := range n {
		out = append(out, keys[i])
	}

	return out
}

func (l List) LeastCommon(n int) []int {
	out := []int{}
	tmp := map[int]int{}
	for _, v := range l {
		tmp[v]++
	}
	keys := []int{}
	for k := range tmp {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return tmp[keys[i]] < tmp[keys[j]]
	})

	for i := range n {
		out = append(out, keys[i])
	}

	return out
}

func (l List) Sum(n int, sort func(int) []int) int {
	mc := sort(n)

	out := 0
	for _, v := range mc {
		if out == 0 {
			out = v
			continue
		}
		out = out * v
	}

	return out
}

func ParseData(raw []byte) (List, error) {
	r := bufio.NewReader(bytes.NewReader(raw))
	out := List{}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("read line: %w", err)
		}
		x, _ := strconv.Atoi(strings.Trim(line, "\n"))
		out = append(out, x)
	}
	return out, nil
}

var (
	//go:embed input.txt
	input string
)

func PartOne(ctx context.Context) error {
	list, err := ParseData([]byte(input))
	if err != nil {
		return fmt.Errorf("parse input: %w", err)
	}

	fmt.Println(list.Sum(3, list.MostCommon))

	return nil
}

func PartTwo(ctx context.Context) error {
	list, err := ParseData([]byte(input))
	if err != nil {
		return fmt.Errorf("parse input: %w", err)
	}

	fmt.Println(list.Sum(3, list.LeastCommon))

	return nil
}
