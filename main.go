package main

import (
	"fmt"
)

func delete(a, b int) float64 {
	return float64(a) / float64(b)
}

func main() {
	a, b := 0, 0
	fmt.Scanf("%d %d", &a, &b)
	result := delete(a, b)
	fmt.Println(result)
}