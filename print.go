package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {

	// text := "Kesiah Valkin"

	// for i := 0; i < len(text); i++ {
	// 	fmt.Println(i)
	// }

	// fmt.Println()
	// fmt.Println()

	// for i, v := range text {
	// 	fmt.Println(i, v)
	// }

	// myName := "Keviah Salkin"
	// // How do we fix the name in the string?

	// sliceName := strings.Fields(myName)
	// sliceName[0] = "Kesiah"
	// sliceName[1] = "Valkin"
	// fmt.Println(sliceName)
	// myName = strings.Join(sliceName, " ")
	// fmt.Println(myName)

	myInfo := "My name is Samuel Momoh and I am 80 years old."
	// Find the age and reduce it by 5 years

	sliceInfo := strings.Fields(myInfo)
	for index, value := range sliceInfo {
		if value == "years" {
			ageString := sliceInfo[index-1]
			// age, _ := strconv.Atoi(ageString)
			// newAge := age - 5
			// sliceInfo[index - 1] = strconv.Itoa(newAge)
			// myInfo = strings.Join(sliceInfo, " ")

			age, _ := strconv.ParseInt(ageString, 10, 64)
			newAge := age - 5
			sliceInfo[index-1] = strconv.Itoa(int(newAge))
			myInfo = strings.Join(sliceInfo, " ")
		}
	}
	fmt.Println(myInfo)

}
