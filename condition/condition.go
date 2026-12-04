package condition

import "fmt"

func CheckCondition() {

	age := 15

	if age >= 18 {
        fmt.Println("Adult")
    } else if age >= 13 {
        fmt.Println("Teenager")
    } else {
        fmt.Println("Child")
    }


	if age := 25; age >= 18 {
        fmt.Println("T")
    }


}

func CheckSwitch() {

	day := "Monday"

	switch day {
	case "Monday":
		fmt.Println("Start of the work week")
	case "Tuesday":
		fmt.Println("Second day of the work week")
	case "Wednesday":
		fmt.Println("Midweek")
	case "Thursday":
		fmt.Println("Almost there")
	case "Friday":
		fmt.Println("Last day of the work week")
	case "Saturday", "Sunday":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Invalid day")
	}

}