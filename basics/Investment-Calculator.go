package main

import (
	"fmt"
	"math"
)

func main() {
	// var declares a variable; := is shorthand for declaring and initializing one.
	// const declares a value that cannot be reassigned.
	var investmentAmount = 1000
	var expectedReturnRate = 0.07
	var years = 10

	// Scanln reads whitespace-separated input and stops at a newline.
	// The & passes a pointer so Scanln can store the entered value in the variable.
	// Other input choices:
	//   fmt.Scan(&value)          reads whitespace-separated values
	//   fmt.Scanf("%d", &value)   reads according to a format string
	fmt.Print("Enter investment amount: ")
	if _, err := fmt.Scanln(&investmentAmount); err != nil {
		fmt.Println("Could not read investment amount:", err)
		return
	}

	// Calculate the future value using the amount entered above.
	var futureValue = math.Pow(1+expectedReturnRate, float64(years)) * float64(investmentAmount)

	// Sprintf returns a formatted string; %.2f means a floating-point value with 2 decimals.
	// For direct output, use fmt.Printf("...%.2f\n", value).
	// Print writes without adding a newline; Println adds spaces and a newline.
	futureValueFormatted := fmt.Sprintf("%.2f", futureValue)
	fmt.Println("The future value of your investment is: $" + futureValueFormatted)
}
