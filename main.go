package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("Guess the number!")

	source := rand.NewSource(time.Now().UnixNano())
	r := rand.New(source)

	secretNumber := r.Intn(100) + 1

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Please input your guess.")

		guessString, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Failed to read line:", err)
			continue 
		}

		guessString = strings.TrimSpace(guessString)

		guess, err := strconv.Atoi(guessString)
		if err != nil {
			fmt.Println("Please type a valid number!")
			continue
		}

		fmt.Printf("You guessed: %d\n", guess)

		if guess < secretNumber {
			fmt.Println("Too small!")
		} else if guess > secretNumber {
			fmt.Println("Too big!")
		} else {
			fmt.Println("You win!")
			break
		}
	}
}