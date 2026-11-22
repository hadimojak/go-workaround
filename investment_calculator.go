package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5

	var investmentAmount float64
	var expectedReturnRate float64
	//var expectedReturnRate = 5.5
	var years float64

	fmt.Print("please enter the invesetment amount : ")
	fmt.Scan(&investmentAmount)

	fmt.Print("please enter the nummber of investment years : ")
	fmt.Scan(&years)

	fmt.Print("please enter the expected return rate : ")
	fmt.Scan(&expectedReturnRate)

	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	fmt.Println(futureValue)
	fmt.Println(futureRealValue)
}
