// Package twentysix
package twentysix

import (
	"github.com/henrywhitaker3/aoc/internal/common"
	"github.com/henrywhitaker3/aoc/internal/twentysix/day1"
	"github.com/henrywhitaker3/aoc/internal/twentysix/day2"
)

func Register(r common.Registerer) {
	r.Set(2026, 1, 1, day1.PartOne)
	r.Set(2026, 1, 2, day1.PartTwo)
	r.Set(2026, 2, 1, day2.PartOne)
	r.Set(2026, 2, 2, day2.PartTwo)
}
