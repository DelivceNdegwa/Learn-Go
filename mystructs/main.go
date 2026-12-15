package main

import "fmt"

func main() {
	user1 := User{"Johnson", "johnson@gmail.com", true, 22}
	fmt.Println(user1)
}

// To note: there is no inheritance in structs

type User struct {
	Name          string
	Email         string
	EmailVerified bool
	Age           int
}
