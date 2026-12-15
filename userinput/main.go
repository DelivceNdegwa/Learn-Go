package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	welcome := "Pizzeria Account"
	fmt.Println(welcome)
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Rate our Pizza Please.")
	rawInput, _ := reader.ReadString('\n')
	sanitizedInput := strings.TrimSpace(rawInput)
	ratingNumber, err := strconv.ParseFloat(sanitizedInput, 64)

	if err != nil {
		fmt.Println(err)
	}
	if ratingNumber <= 5 && ratingNumber >= 0 && err == nil {
		fmt.Println("Thank you for rating us:", ratingNumber)
	} else {
		fmt.Println("Rating must fall between 0 and 5")
	}
}
