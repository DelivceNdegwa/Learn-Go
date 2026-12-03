package main

import "fmt"

func main() {
	task1 := "Learn GO basics"
	task2 := "Build a simple HTTP Server in GO"
	task3 := "Start diving into more go"

	todoItems := []string{task1, task2, task3}
	fmt.Println("#####TODO LIST####")
	fmt.Println("My tasks:", todoItems)

	// For loop
	displaySlice(todoItems)
}

func displaySlice(s []string) {
	for i, item := range s {
		fmt.Printf("%d. %s\n", i+1, item)
	}
}
