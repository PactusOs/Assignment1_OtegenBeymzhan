package main

import (
	"fmt"
	"strconv"
)

func Menu() int {
	for {
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List avaible")
		fmt.Println("0. Back")
		var input string
		var n int
		fmt.Scanln(&input)
		var err error
		n, err = strconv.Atoi(input)
		if err == nil && (1 <= n && n <= 4) {
			return n
		}
		if err == nil && n == 0 {
			continue
		}
		fmt.Println("Invalid choice.")
	}
}
func main() {
	var choice int = Menu()
	fmt.Printf("You selected option: %d\n", choice)
}
