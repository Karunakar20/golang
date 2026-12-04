package loops

import "fmt"

func Loops() {

	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	i := 1

	for i < 5 {
		fmt.Println(i)
		i++
	}
    // while loop
	for {
		fmt.Println("Infinite loop")
		break
	}

}
