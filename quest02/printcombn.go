package main

import "fmt"

func helper(n int, start int, combo []int) {
	if len(combo) == n {
		for i := 0; i < len(combo); i++ {
			fmt.Printf("%c", '0'+combo[i])
		}
		if combo[0] != 10-n {
			fmt.Printf(", ")
		}
		return
	}

	for i := start; i <= 9; i++ {
		helper(n, i+1, append(combo, i))
	}
}

func PrintCombN(n int) {
	helper(n, 0, []int{})
}
