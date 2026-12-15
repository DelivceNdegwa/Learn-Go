package main

import "fmt"

/*
In go, memory allocation and de-allocation happens automatically

There are two functions used for creation and allocation:

1. new()
- It is used to only allocate the memory but not initialize it
- When memory is allocated we get the memory address
- zeroed storage: this means that it cannot hold data yet

2. make()
- It allocates memory and initialize it, so it is ready to be used
- When memory is allocated we get a memory address
- It has non zeroed storage: This means that it can hold data

- A pointer can be used to reference a memory address.

Garbage Collection
- It happens automatically
- An item has to become nil or out of scope
- GOGC variable in(go env), sets the initial garbage collection target percentage
- It uses the mark and sweep algorithm, where marking involves getting the memory that is still live, i.e they are still being used y the a
Definitions
1. Allocation: This is the total memory allocated it includes the live, new and garbage memory
2. Live memory/data: This is data still accessible by the program
3. Newly allocated memory: This is the memory space available after cleanup by the GC, with the percentage considered from
total live memory, and in relation to GOGC
4. Garbage data: This is data that can no longer be used by the program, eg, nil, or out of scope data, and will be collected
5. GOGC - This is the env variable used by GO to determine the percentage for GC regulation, i.e if I have a space of 100mb, and 40mb is live
while the rest is garbage data, if GOGC is set to 100%, it will be 100% of the live data i.e 40mb will be newly allocated, and the 60mb will be cleared for allocation elsewhere.
6. GOMEMLIMIT - This is the env that is responsible for regulation of how much RAM our Go application can use.

When a GO application runs, it uses memory for different purposes, not all memory is managed by the garbage collector.

Types of memory managed by GO

A. GC Managed Memory
1. Heap - Objects and data dynamically allocated by my go application
2. Goroutine stacks - Memory used by goroutines for function calls, local variables and execution state. They are managed by the go runtime, but stack memory is not garbage collected
like heap objects.
3. Runtime data structures - Book keeping, scheduler, Garbage collection metadata

B. Non GC Managed Memory
1. C Allocations - Memory allocated by C libraries goes through the CGO
2. Memory mapped files - Files or regions mapped into the process address space
3. Other OS allocations - Memory consumed by external libraries or other external resourc

*/

func main() {
	fmt.Println("A class on memory management and garbage collection")
}
