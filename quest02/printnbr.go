package main

import (
	"fmt"
)

func PrintNbr(n int) {

	digits := []int{}

	if n == 0 {
		fmt.Printf("0")
		return
	}
	if n < 0 {
		fmt.Printf("-")
		n = n * -1
	}

	for n > 0 {
		digit := n % 10
		n = n / 10
		digits = append(digits, digit)
	}

	for i := len(digits) - 1; i >= 0; i-- {
		fmt.Printf("%c", '0'+digits[i])
	}

}
