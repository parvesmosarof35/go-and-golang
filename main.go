package main

import "fmt"

func main() {

	a:="42.3" // string type
	b:= 3.14 // float64 type
	c:= 100 // integer type
	d:= true // boolean type
	man:= "John"

	// Type-specific operations
	a = a + " is a string" // string concatenation
	// a = a + 10 // invalid operation: mismatched types string and int
	// a = 50 // invalid operation: mismatched types string and int

	d = !d // negation operator
	// d = "hello" // invalid operation: mismatched types string and bool

	const p = 10
	// p = 20 // invalid operation: cannot assign to p (constant value)
	



	fmt.Println("Hello, World!" + fmt.Sprintf(" %t", d)) // true type bool
	fmt.Println("Hello, World!" + fmt.Sprintf(" %d", c)) // 100 type int
	fmt.Println("Hello, World!" + fmt.Sprintf(" %f", b)) // 3.140000 type float64
	fmt.Println("Hello, World!" + fmt.Sprintf(" %s", a)) // 42.3 type string


	if (b < 22 ) {
		println("b is less than 22"); // here this is true so this block will execute others
	}else if (b == 22 || man == "John") {   //logical OR operator if either condition is true 
		println("b is equal to 22 or man is John");
	}else{
		println("b is greater than 22");
	}

	fmt.Println(man);
}