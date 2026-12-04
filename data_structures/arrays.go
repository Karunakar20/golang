package data_structures

import "fmt"

func Arrays() {
	// Arrays are fixed-size collections of elements of the same type.
	// The size of an array is part of its type, so arrays cannot be resized.
	
	// numbers := [5]int{1, 2, 3, 4, 5} // An array of 5 integers

	// numbers = [5]int{1, 2, 3, 4, 5, }

	numbers := [5]int{10, 20, 30,10,}

	// numbers = append(numbers, 40, 50) // Appending elements to the slice

	
	// fmt.Println(cap(numbers)) // Output: 5

	// for i := 0; i < len(numbers); i++ {
	// 	fmt.Println(numbers[i])
	// }

	for _, num := range numbers {
		fmt.Println(num)
		// fmt.Println("Index:", index, "Value:", num)
	}





}