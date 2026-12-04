package main

import "fmt"

/*
I am going to create a shopping list creater on budget
- One will set the budget they need
- They can then start adding items and their price
*/
var totalSpent int = 0

func addShoppingList(shoppingList []string, shoppingItem string, price int) []string {
	shoppingList = append(shoppingList, shoppingItem)
	totalSpent += price
	return shoppingList
}

func checkBudget(setBudget int) bool {
	if totalSpent > setBudget {
		return false
	}
	return true
}

func main() {
	fmt.Println("SHOPPING LIST MAKER")
	var shoppingList []string
	myBudget := 3000
	shoppingList = addShoppingList(shoppingList, "Soap", 400)
	shoppingList = addShoppingList(shoppingList, "Flour", 600)
	shoppingList = addShoppingList(shoppingList, "Rice", 1200)
	for _, receiptMessage := range shoppingList {
		fmt.Printf("Added %s\n", receiptMessage)
	}
	onBudget := "No"
	fmt.Println(checkBudget(myBudget))
	if checkBudget(myBudget) {
		onBudget = "Yes"
	}
	fmt.Printf("Were you on budget?: %s, you spent %d, and your budget was %d\n", onBudget, totalSpent, myBudget)
}
