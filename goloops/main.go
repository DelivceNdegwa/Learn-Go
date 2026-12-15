package main

import "fmt"

func main() {
	// Loops
	//for i := 0; i < 10; i++{
	//	fmt.Println(i)
	//}
	//
	//testData := []string{"Alpha", "Beta", "Sigma", "Theta"}
	//for i := range testData{
	//	fmt.Println(testData[i])
	//}
	//
	//for _, item := range testData{
	//	fmt.Println(item)
	//}

	//for i := 1; i <= 10; i++ {
	//	if i == 2 {
	//		break
	//	}
	//	fmt.Println(i)
	//}
	for i := 1; i <= 10; i++ {
		if i == 2 {
			continue
		}
		if i == 4 {
			goto gotoTest
		}
		fmt.Println(i)
	}
gotoTest:
	fmt.Println("Testing go to")
}
