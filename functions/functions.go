package functions

import "fmt"

// func add (a int, b int) int {
// 	result := a + b
// 	return result
// }

func calculate(a, b int) (sum int) {

    sum = a + b

    return sum
}

func add(a int, b int) int {
    return a + b
}

func subtract(a int, b int) int {
	return a - b
}

func calculates(a, b int, operation func(int, int) int) int {
    result := operation(a, b)
    return result
}

func Functions() {
	// Functions are reusable blocks of code that perform a specific task.
	// They can take parameters and return values.

	// Function with no parameters and no return value

	// add := add(5, 3)
	// result := calculate(5, add)
	// fmt.Println(result)

	// Higher-order functions
	result := calculates(10,20,add)
	subtractResult := calculates(10, 5, subtract)
    fmt.Println(result)
	fmt.Println(subtractResult)
}

