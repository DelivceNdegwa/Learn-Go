package main

import "fmt"

func main() {
	task1 := "Learn GO basics"
	task2 := "Build a simple HTTP Server in GO"
	task3 := "Start diving into more go"

	todoItems := [3]string{task1, task2, task3}
	fmt.Println("#####TODO LIST####")
	fmt.Println("My tasks:", todoItems)

	// For loop
	for _, item := range todoItems {
		fmt.Println(item)
	}
}
