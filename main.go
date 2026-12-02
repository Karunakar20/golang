package main
// Executable packages – used to create runnable programs.
// Library packages – used to provide reusable functionality to other packages.

import "golang/variables"
import "fmt"

// Function	Purpose
// fmt.Println()	Prints values with a newline
// fmt.Print()	Prints without automatically adding a newline
// fmt.Printf()	Prints formatted output
// fmt.Scan()	Reads input
// fmt.Sprintf()	Returns formatted text as a string

func main(){
	fmt.Println("Hello, World!")
	variables.PrintVariables()
	
}