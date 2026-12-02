// Package day2
package day2

import (
	"context"
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

type Colour rune

const (
	Red    Colour = 'r'
	Orange Colour = 'o'
	Yellow Colour = 'y'
	Green  Colour = 'g'
	Blue   Colour = 'b'
	Violet Colour = 'v'
)

var (
	ValidColours = []Colour{Red, Orange, Yellow, Green, Blue, Violet}
)

type Program struct {
	input   []Colour
	current Colour
}

func (p *Program) Reset() {
	p.current = Red
}

func (p *Program) Travel() int {
	out := 0
	for _, c := range p.input {
		out += p.TravelTo(c)
	}
	return out
}

func (p *Program) TravelTo(c Colour) int {
	start := slices.Index(ValidColours, p.current)
	for distance := 1; distance <= len(ValidColours); distance++ {
		if ValidColours[(start+distance)%len(ValidColours)] == c {
			p.current = c
			return distance
		}
	}
	return 0
}

func (p *Program) costOfMovement(c Colour) int {
	pos := p.current
	cost := p.TravelTo(c)
	p.current = pos
	return cost
}

// SortMax sorts the input slice into an order of max distance
func (p *Program) SortMax() {
	initial := p.current
	sorted := []Colour{}
	used := []int{}
	for range len(p.input) {
		max := 0
		maxIndex := 0
		for ii, c := range p.input {
			if slices.Contains(used, ii) {
				continue
			}
			cost := p.costOfMovement(c)
			if cost > max {
				max = cost
				maxIndex = ii
			}
		}
		sorted = append(sorted, p.input[maxIndex])
		used = append(used, maxIndex)
		p.current = p.input[maxIndex]
	}
	p.input = sorted
	p.current = initial
}

func ParseInstructions(data []byte) ([]Colour, error) {
	out := []Colour{}
	for _, char := range strings.Trim(string(data), "\n") {
		c := Colour(char)
		if !slices.Contains(ValidColours, c) {
			return nil, fmt.Errorf("invalid colour %s", string(char))
		}
		out = append(out, Colour(char))
	}
	return out, nil
}

func ParseData(data []byte) (*Program, error) {
	instr, err := ParseInstructions(data)
	if err != nil {
		return nil, fmt.Errorf("parse colours: %w", err)
	}
	return &Program{
		input:   instr,
		current: Red,
	}, nil
}

var (
	//go:embed input.txt
	input string
)

func PartOne(ctx context.Context) error {
	program, err := ParseData([]byte(input))
	if err != nil {
		return fmt.Errorf("parse input: %w", err)
	}
	fmt.Print(program.Travel())
	return nil
}

func PartTwo(ctx context.Context) error {
	program, err := ParseData([]byte(input))
	if err != nil {
		return fmt.Errorf("parse input: %w", err)
	}
	program.SortMax()
	fmt.Print(program.Travel())
	return nil
}
