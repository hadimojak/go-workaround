package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5

	var investmentAmount float64
	var expectedReturnRate float64
	var years float64

	fmt.Print("please enter the invesetment amount : ")
	fmt.Scan(&investmentAmount)

	fmt.Print("please enter the nummber of investment years : ")
	fmt.Scan(&years)

	fmt.Print("please enter the expected return rate : ")
	fmt.Scan(&expectedReturnRate)

	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	formattedFV := fmt.Sprintf("future value is : %.3f\n", futureValue)
	formattedinflationFV := fmt.Sprintf("future value with inflation is : %.3f", futureRealValue)
	// fmt.Println("future value is : ", futureValue)
	// fmt.Print("future value is : %.3f\nfuture value with inflation is : %.3f", futureValue, futureRealValue)
	// fmt.Print(`future value is : %.3f\n

	// future value with inflation is : %.3f`, futureValue, futureRealValue)
	// fmt.Println("future value with inflation is : ", futureRealValue)
	fmt.Print(formattedFV, formattedinflationFV)

}
