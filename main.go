package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	randomNumber := rand.Int64N(100 + 1)
	inputsByUser := [10]int64{}

	fmt.Println("A random number is created. Try to get the correct number:")

	for i := 0; i < len(inputsByUser); i++ {
		fmt.Printf("[%d] Chose a number: ", i + 1)
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		inputText := scanner.Text()
		input := strings.TrimSpace(inputText)

		inputValue, err := strconv.ParseInt(input, 10, 64)
		if err != nil {
			fmt.Println("Input need by a number")
			i--
			continue
		} 

		inputsByUser[i] = int64(inputValue)
		inputNumber := inputsByUser[i]

		switch {
			case inputNumber < randomNumber:
				fmt.Println("The number is larger")
			case inputNumber > randomNumber:
				fmt.Println("The number is smaller")
			default:
				fmt.Println("You win! The number is", randomNumber)
				return
		}
	}

	fmt.Println("You lose...")
	fmt.Println("Your choices:", inputsByUser)
	fmt.Println("The number was:", randomNumber)
}
