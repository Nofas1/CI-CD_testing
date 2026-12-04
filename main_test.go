package main

import (
	"testing"
	"fmt"
)

func TestDelete(t *testing.T) {
	tests := []struct {
		a, b     int
		expected float64
	}{
		{5, 2, 2.5},
		{10, 5, 2.0},
		{0, 1, 0.0},
		{7, 3, 2.3333333333333335},
		{1, 0, 0.0},
	}
	
	for _, test := range tests {
		res := delete(test.a, test.b)
		if test.expected != res {
			t.Errorf("delete(%d, %d) = %f; expected %f", test.a, test.b, res, test.expected)
		} else {
			fmt.Printf("delete(%d, %d) = %f; expected %f\n", test.a, test.b, res, test.expected)
		}
	}
}
