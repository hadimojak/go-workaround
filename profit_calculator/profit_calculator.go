package main

import (
	"fmt"
)

func main() {

	// fmt.Print("please insert the number of revenue : ")
	// fmt.Scan(&revenue)
	revenue := getInput("please insert the number of revenue : ")
	expanses := getInput("please insert the number of expanses :  ")
	tax_rate := getInput("please insert the number of tax_rate : ")

	// fmt.Print("please insert the number of expanses : ")
	// fmt.Scan(&expanses)

	// fmt.Print("please insert the number of tax_rate : ")
	// fmt.Scan(&tax_rate)

	// var EBT float64 = revenue - expanses
	// var profit float64 = EBT - (EBT * (tax_rate / 100))
	// var ratio float64 = EBT /
	EBT, profit, ratio := calculations(revenue, expanses, tax_rate)

	fmt.Println("your earning before tax is ", EBT)
	fmt.Println("your earning after tax is ", profit)
	fmt.Printf("your ratio for this inventment is %.3f", ratio) 
}

// func getInput(message string, placeHolder *float64) {
// 	fmt.Print(message)
// 	fmt.Scan(placeHolder)
// }

func getInput(message string) float64 {
	var userInput float64

	fmt.Print(message)
	fmt.Scan(&userInput)
	return userInput
}

func calculations(revenue float64, expanses float64, tax_rate float64) (EBT float64, profit float64, ratio float64) {
	EBT = revenue - expanses
	profit = EBT - (EBT * (tax_rate / 100))
	ratio = EBT / profit
	return EBT, profit, ratio
}
