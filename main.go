package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("TODOLIST")
	http.HandleFunc("/", home)
	http.ListenAndServe(":8080", nil)
}

func home(writer http.ResponseWriter, request *http.Request) {
	var welcome = "TODOLIST IS HERE testing"
	fmt.Fprintln(writer, welcome)
}

/*
GOLANG TYPES

*/
