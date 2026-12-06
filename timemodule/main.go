package main

import (
	"fmt"
	"time"
)

func main() {
	currentTime := time.Now()
	fmt.Println(currentTime.Format("02 January 2006 15:04:05"))
	nextBirthday := time.Date(2027, time.October, 9, 0, 0, 0, 0, time.Local)
	fmt.Println(nextBirthday.Format("02 January 2006"))
}
