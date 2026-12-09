package main

import "fmt"

/*
Why Pointers
- In go, when we pass a value to a function, or assign it to another variable, the value is copied.
This leads to:
- Irregularities in handling that data - As it is not reading now from the same memory allocated
- Memory wastage due to the copies created
Pointers give the assurance that we are referencing the desired memory address always.


Declaring a pointer
- It can be declared using var, just like a normal variable with the difference being, including '*' before the datatype, and on this it is
important to include the datatype of the pointer. If just declared, its value at that point is nil, as opposed to 0 if for an integer variable, or ""
for a string variable
i.e var ptr *string - Would create a  string pointer


Referencing an existing memory address from a variable using a pointer
if we have myNumber := 12, we can have a pointer that points to its memory address by doing var myPointer = &myNumber. This will create a pointer that references,
the variable 'myNumber`s' memory address. The `&` is the address-of operator. It obtains the memory address of a variable.

If we printend mypointer, we would get its value as the memory address of myNumber, but if the intention is to find the actual number, we can use *myPointer, and we will get the 12

We can also modify the value of the address data by using the pointer, i.e we can modify the value of myNumber, by using *myPointer
i.e
*myPointer = *myPointer + 3 will change the value on myNumber to 15


In summary
- In Go, assigning a value to another variable or passing it to a function copies that value.
- Changes to the copy do not affect the original variable.
- Pointers allow us to refer to an existing variable through its memory address.
- Using a pointer, we can access or modify the original variable without making another copy of the underlying value.
*/

func main() {
	fmt.Println("Welcome to a class on go pointers")
	myNumber := 12
	var myPointer = &myNumber
	fmt.Println("My pointer(memory address) value", myPointer)
	// Differencing
	fmt.Println("My pointer(actual value stored in the address) value", *myPointer)
	*myPointer += 3
	fmt.Println("Value of myNumber: ", myNumber)
}
