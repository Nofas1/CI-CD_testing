package main

import (
	"fmt"
)

func divide(a, b int) float64 {
	if b == 0 {
		return 0.0
	}
	return float64(a) / float64(b)
}

func main() {
	a, b := 0, 0
	fmt.Scanf("%d %d", &a, &b)
	result := divide(a, b)
	fmt.Printf("%f\n", result)
}
