package main

import "fmt"

func main() {
	str := "I love Go!"
	for i := 0; i < 7; i++ {
		fmt.Println(str)
	}

	fmt.Println()

	for range 7 {
		fmt.Println(str)
	}

	fmt.Println()

	for range 7 {
		fmt.Println("I love Go!")
	}
}
