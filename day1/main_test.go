package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCountPart1(t *testing.T) {
	input := []Rotation{
		{
			dir: 0,
			val: 68,
		},
		{
			dir: 0,
			val: 30,
		},
		{
			dir: 1,
			val: 48,
		},
		{
			dir: 0,
			val: 5,
		},
		{
			dir: 1,
			val: 60,
		},
		{
			dir: 0,
			val: 55,
		},
		{
			dir: 0,
			val: 1,
		},
		{
			dir: 0,
			val: 99,
		},
		{
			dir: 1,
			val: 14,
		},
		{
			dir: 0,
			val: 82,
		},
	}

	c := countPart1(50, input)
	require.Equal(t, c, 3)
}

func TestCountPart2(t *testing.T) {
	input := []Rotation{
		{
			dir: 0,
			val: 68,
		},
		{
			dir: 0,
			val: 30,
		},
		{
			dir: 1,
			val: 48,
		},
		{
			dir: 0,
			val: 5,
		},
		{
			dir: 1,
			val: 60,
		},
		{
			dir: 0,
			val: 55,
		},
		{
			dir: 0,
			val: 1,
		},
		{
			dir: 0,
			val: 99,
		},
		{
			dir: 1,
			val: 14,
		},
		{
			dir: 0,
			val: 82,
		},
	}

	c := countPart2(50, input)
	require.Equal(t, c, 6)
}
