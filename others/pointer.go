package others

import "fmt"


func Pointers() {

	a := 10
	ptr := &a 
	// a = 20

	fmt.Println("Value of a:", a)
	fmt.Println("Address of a:", ptr)
	fmt.Println("Value at address:", *ptr)
	*ptr = 20
	fmt.Println("Value of a after modification:", a)
	fmt.Println("Value at address after modification:", ptr)



}
	
	