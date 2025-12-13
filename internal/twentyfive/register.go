// Package twentyfive
package twentyfive

import (
	"github.com/henrywhitaker3/aoc/internal/common"
	"github.com/henrywhitaker3/aoc/internal/twentyfive/day1"
	"github.com/henrywhitaker3/aoc/internal/twentyfive/day2"
	"github.com/henrywhitaker3/aoc/internal/twentyfive/day3"
	"github.com/henrywhitaker3/aoc/internal/twentyfive/day4"
	"github.com/henrywhitaker3/aoc/internal/twentyfive/day5"
	"github.com/henrywhitaker3/aoc/internal/twentyfive/day6"
	"github.com/henrywhitaker3/aoc/internal/twentyfive/day7"
	"github.com/henrywhitaker3/aoc/internal/twentyfive/day9"
)

func Register(r common.Registerer) {
	r.Set(2025, 1, 1, day1.PartOne)
	r.Set(2025, 1, 2, day1.PartTwo)
	r.Set(2025, 2, 1, day2.PartOne)
	r.Set(2025, 2, 2, day2.PartTwo)
	r.Set(2025, 3, 1, day3.PartOne)
	r.Set(2025, 3, 2, day3.PartTwo)
	r.Set(2025, 4, 1, day4.PartOne)
	r.Set(2025, 4, 2, day4.PartTwo)
	r.Set(2025, 5, 1, day5.PartOne)
	r.Set(2025, 5, 2, day5.PartTwo)
	r.Set(2025, 6, 1, day6.PartOne)
	r.Set(2025, 6, 2, day6.PartTwo)
	r.Set(2025, 7, 1, day7.PartOne)
	r.Set(2025, 7, 2, day7.PartTwo)
	r.Set(2025, 9, 1, day9.PartOne)
}
