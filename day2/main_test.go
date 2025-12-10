package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCount(t *testing.T) {

	line := `11-22,95-115,998-1012,1188511880-1188511890,222220-222224,1698522-1698528,446443-446449,38593856-38593862,565653-565659,824824821-824824827,2121212118-2121212124`

	vals := parse(line)

	result := InvalidIDs(vals)
	// require.Equal(t, result, int64(1227775554))
	require.Equal(t, result, int64(4174379265))
}
