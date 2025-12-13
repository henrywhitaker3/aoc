// Package day9
package day9

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/henrywhitaker3/aoc/internal/caching"
	"github.com/henrywhitaker3/aoc/internal/grid"
)

type Tiles []grid.Point

func ParseData(data []byte) (Tiles, error) {
	r := bufio.NewReader(bytes.NewReader(data))
	out := Tiles{}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("read line: %w", err)
		}
		spl := strings.Split(strings.Trim(line, "\n"), ",")
		x, _ := strconv.Atoi(spl[0])
		y, _ := strconv.Atoi(spl[1])
		out = append(out, grid.NewPoint(x, y))
	}
	return out, nil
}

func Area(a, b grid.Point) int {
	dx := int(math.Abs(float64(a.X()-b.X()))) + 1
	dy := int(math.Abs(float64(a.Y()-b.Y()))) + 1
	return dx * dy
}

func LargestArea(tiles Tiles) int {
	out := 0
	cache := caching.Memoise[int]()
	for i, t := range tiles {
		for j, it := range tiles {
			if i == j {
				continue
			}
			if val := cache.Run(grid.Keys(grid.Sort(t, it)...), func() int {
				return Area(t, it)
			}); val > out {
				out = val
			}
		}
	}
	return out
}

var (
	//go:embed input.txt
	input string
)

func PartOne(ctx context.Context) error {
	tiles, err := ParseData([]byte(input))
	if err != nil {
		return fmt.Errorf("parse input: %w", err)
	}

	fmt.Printf("Largest: %d\n", LargestArea(tiles))

	return nil
}
