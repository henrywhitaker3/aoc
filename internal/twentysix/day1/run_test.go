package day1

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	//go:embed sample.txt
	sample string
)

func TestItLoadsData(t *testing.T) {
	list, err := ParseData([]byte(sample))
	require.Nil(t, err)

	require.Len(t, list, 21)
}

func TestItFindsThe3MostCommon(t *testing.T) {
	list, err := ParseData([]byte(sample))
	require.Nil(t, err)

	out := list.MostCommon(3)
	require.Len(t, out, 3)
	require.Contains(t, out, 76)
	require.Contains(t, out, 57)
	require.Contains(t, out, 43)
}

func TestItSums3MostCommon(t *testing.T) {
	list, err := ParseData([]byte(sample))
	require.Nil(t, err)

	require.Equal(t, 186276, list.Sum(3, list.MostCommon))
}

func TestItSums3LeastCommon(t *testing.T) {
	list, err := ParseData([]byte(sample))
	require.Nil(t, err)

	require.Equal(t, 193050, list.Sum(3, list.LeastCommon))
}
