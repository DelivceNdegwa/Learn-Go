package main

import "fmt"

func main() {
	task1 := "Learn GO basics"
	task2 := "Build a simple HTTP Server in GO"
	task3 := "Start diving into more go"

	todoItems := []string{task1, task2, task3}
	fmt.Println("#####TODO LIST####")
	fmt.Println("My tasks:", todoItems)

	result := addTodo(todoItems, "Go for a run", 3)
	displaySlice(result)
}

func displaySlice(s []string) {
	for i, item := range s {
		fmt.Printf("%d. %s\n", i+1, item)
	}
}

func addTodo(mySlice []string, newTodo string, limit int) []string {
	length := len(mySlice)
	if length >= limit {
		fmt.Printf("List limit of %d reached, unable to add new todo %s\n", limit, newTodo)
		return []string{}
	}
	result := append(mySlice, newTodo)
	return result
}
