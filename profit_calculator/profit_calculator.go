package main

import (
	"fmt"
)

func main() {
	var revenue float64
	var expanses float64
	var tax_rate float64

	fmt.Print("please insert the number of revenue : ")
	fmt.Scan(&revenue)

	fmt.Print("please insert the number of expanses : ")
	fmt.Scan(&expanses)

	fmt.Print("please insert the number of tax_rate : ")
	fmt.Scan(&tax_rate)

	var EBT float64 = revenue - expanses
	var profit float64 = EBT - (EBT * (tax_rate / 100))
	var ratio float64 = EBT / profit

	fmt.Println("your earning before tax is ", EBT)
	fmt.Println("your earning after tax is ", profit)
	fmt.Println("your ratio for this inventment is ", ratio)

}
