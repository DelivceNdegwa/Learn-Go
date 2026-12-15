package main

import (
	"fmt"
	"sort"
)

/*
How slicing works in go
- We use []type{} to create a slice/list, i.e unlike an array this has no limits
Eg var fruits = []string{"Mango", "Banana"}

We can add items using: append(fruits, "Orange")

We can create an actual slice by doing
append(fruits[1:])
- This would mean from index 1 going forward, so a new slice will be created from 1

append(fruits[1:3])
- Start at index one and finish on index 3

We can get the vice-versa i.e the last n items by starting from the end negative i.e [-n:]

*/

func main() {
	var fruits = []string{"Apple", "Pinneapple", "Orange"}
	fmt.Println(fruits)
	fruits = append(fruits, "Passion")
	fmt.Println(fruits)

	//fruits = append(fruits[2:]) -> [Orange Passion]

	////	 Getting the last N fruits
	//var largestIndex int = len(fruits)
	//var nLimiter int = 2
	//var lastN int = largestIndex - nLimiter
	//if lastN < 0 {
	//	fmt.Printf("Use a smaller size, the limit is %d", largestIndex)
	//} else {
	//	fruits = append(fruits[lastN:])
	//	fmt.Println(fruits)
	//}
	//  Getting from the start
	//fruits = append(fruits[:1])
	//fmt.Println(fruits)
	// To note: It is exclusive of the last index, i.e this acts as a normal list i.e not as an index, i.e the 1 in this case brings the first item in the list not the 1st index,  0, would be nothing, so when getting from the start or x:y it is exclusive of the last index

	// Sorting
	fmt.Println(sort.StringsAreSorted(fruits))
	sort.Strings(fruits)
	fmt.Println(fruits)

	// How to remove an item from a slice based on index
	var skills = []string{"backend", "android", "cybersecurity", "datascience", "quantum physics", "web", "devops"}
	fmt.Println(skills)
	// We will remove quantum physics
	skills = append(skills[:4], skills[5:]...)
	fmt.Println(skills)
}
