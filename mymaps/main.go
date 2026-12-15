package main

import "fmt"

func main() {
	myLanguages := make(map[string]string)
	myLanguages["fr"] = "france"
	myLanguages["en"] = "English"

	for key, value := range myLanguages {
		fmt.Println(key, value)
	}
}
