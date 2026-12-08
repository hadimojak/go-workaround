package main

import (
	"fmt"
	"math"
)

const inflationRate = 2.5

func main() {

	var investmentAmount float64
	var expectedReturnRate float64
	var years float64

	// fmt.Print("please enter the invesetment amount : ")
	outputText("please enter the invesetment amount : ")
	fmt.Scan(&investmentAmount)

	// fmt.Print("please enter the nummber of investment years : ")
	outputText("please enter the nummber of investment years : ")
	fmt.Scan(&years)

	// fmt.Print("please enter the expected return rate : ")
	outputText("please enter the expected return rate : ")
	fmt.Scan(&expectedReturnRate)

	// futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	// futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)
	futureValue, futureRealValue := calculateFutureValue(investmentAmount, expectedReturnRate, years)
	// futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	// futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	formattedFV := fmt.Sprintf("future value is : %.3f\n", futureValue)
	formattedinflationFV := fmt.Sprintf("future value with inflation is : %.3f", futureRealValue)
	// fmt.Println("future value is : ", futureValue)
	// fmt.Print("future value is : %.3f\nfuture value with inflation is : %.3f", futureValue, futureRealValue)
	// fmt.Print(`future value is : %.3f\n

	// future value with inflation is : %.3f`, futureValue, futureRealValue)
	// fmt.Println("future value with inflation is : ", futureRealValue)
	fmt.Print(formattedFV, formattedinflationFV)

}

func outputText(text string) {
	fmt.Print(text)
}

func calculateFutureValue(investmentAmount float64, expectedReturnRate float64, years float64) (fv float64, rfv float64) {

	fv = investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	rfv = fv / math.Pow(1+inflationRate/100, years)

	return fv, rfv
	// return we can run this instead
}
