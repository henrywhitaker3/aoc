package grid

import (
	"fmt"
	"slices"
	"strings"
)

func Sort(points ...Point) []Point {
	slices.SortFunc(points, func(a, b Point) int {
		if a.X() != b.X() {
			if a.X() < b.X() {
				return -1
			}
			return 1
		}
		if a.Y() != b.Y() {
			if a.Y() < b.Y() {
				return -1
			}
			return 1
		}
		return 0
	})
	return points
}

func Keys(points ...Point) string {
	out := []string{}
	for _, p := range points {
		out = append(out, fmt.Sprintf("%d,%d", p.X(), p.Y()))
	}
	return strings.Join(out, ":")
}
