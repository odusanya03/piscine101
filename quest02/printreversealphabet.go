package main

import "fmt"

func PrintReverseAlphabet() {
	for i := 'z'; i >= 'a'; i-- {
		fmt.Print(string(i))
	}
}
