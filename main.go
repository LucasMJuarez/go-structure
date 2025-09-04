package main

import "fmt"

func main() {
	var a = [...]int{1, 2, 3, 4, 5}

	a[0] = 10

	for i := 0; i < len(a); i++ {
		fmt.Println(a[i])
	}

	for index, value := range a {
		fmt.Printf("Index: %d, Value: %d\n", index, value)
	}

	//matriz bidimensional

	var matriz = [5][5]int{
		{1, 2, 3, 4, 5},
		{6, 7, 8, 9, 10},
		{11, 12, 13, 14, 15},
		{16, 17, 18, 19, 20},
		{21, 22, 23, 24, 25},
	}

	for i := range len(matriz) {
		for j := 0; j < len(matriz[i]); j++ {
			fmt.Printf("m[%d][%d] = %d\n", i, j, matriz[i][j])
		}
	}
}
