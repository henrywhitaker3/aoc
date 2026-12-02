package day2

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestItMovesOnce(t *testing.T) {
	p, err := ParseData([]byte("o"))
	require.Nil(t, err)

	require.Equal(t, 1, p.Travel())
	p.input = []Colour{Red}
	p.Reset()
	require.Equal(t, 6, p.TravelTo(Red))
}

func TestItCalculatesMovement(t *testing.T) {
	tcs := []struct {
		input    string
		distance int
	}{
		{
			input:    "roygbv",
			distance: 11,
		},
		{
			input:    "vbgyor",
			distance: 30,
		},
		{
			input:    "vvvvvv",
			distance: 35,
		},
	}

	for _, c := range tcs {
		t.Run(c.input, func(t *testing.T) {
			p, err := ParseData([]byte(c.input))
			require.Nil(t, err)

			require.Equal(t, c.distance, p.Travel())
		})
	}
}

func TestItCalculatesMaxDistance(t *testing.T) {
	tcs := []struct {
		input    string
		distance int
	}{
		{
			input:    "vrvbvg",
			distance: 33,
		},
		{
			input:    "groovyyoyo",
			distance: 55,
		},
		{
			input:    "roygbvroygbvroygbv",
			distance: 103,
		},
	}

	for _, c := range tcs {
		t.Run(c.input, func(t *testing.T) {
			p, err := ParseData([]byte(c.input))
			require.Nil(t, err)
			p.SortMax()
			require.Equal(t, c.distance, p.Travel())
		})
	}
}
