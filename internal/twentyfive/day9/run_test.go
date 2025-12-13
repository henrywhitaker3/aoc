package day9

import (
	_ "embed"
	"testing"

	"github.com/henrywhitaker3/aoc/internal/grid"
	"github.com/stretchr/testify/require"
)

var (
	//go:embed sample.txt
	sample string
)

func TestItParsesData(t *testing.T) {
	tiles, err := ParseData([]byte(sample))
	require.Nil(t, err)
	require.Equal(t, 8, len(tiles))
}

func TestItCalculatesArea(t *testing.T) {
	tcs := []struct {
		name     string
		a        grid.Point
		b        grid.Point
		expected int
	}{
		{
			name:     "checks area one way",
			a:        grid.NewPoint(2, 5),
			b:        grid.NewPoint(9, 7),
			expected: 24,
		},
		{
			name:     "checks area the other way",
			a:        grid.NewPoint(9, 7),
			b:        grid.NewPoint(2, 5),
			expected: 24,
		},
		{
			name:     "another one",
			a:        grid.NewPoint(7, 1),
			b:        grid.NewPoint(11, 7),
			expected: 35,
		},
	}

	for _, c := range tcs {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.expected, Area(c.a, c.b))
		})
	}
}

func TestItCalculatesTheLargestArea(t *testing.T) {
	tiles, err := ParseData([]byte(sample))
	require.Nil(t, err)
	require.Equal(t, 50, LargestArea(tiles))
}
