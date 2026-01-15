package main

import "fmt"

func main() {

	a:="42.3"
	b:= 3.14
	c:= 100
	d:= true

	d = !d // negation operator
	// d = "hello" // invalid operation: mismatched types string and bool

	const p = 10
	// p = 20 // invalid operation: cannot assign to p (constant value)
	



	fmt.Println("Hello, World!" + fmt.Sprintf(" %t", d)) // true type bool
	fmt.Println("Hello, World!" + fmt.Sprintf(" %d", c)) // 100 type int
	fmt.Println("Hello, World!" + fmt.Sprintf(" %f", b)) // 3.140000 type float64
	fmt.Println("Hello, World!" + fmt.Sprintf(" %s", a)) // 42.3 type string
}