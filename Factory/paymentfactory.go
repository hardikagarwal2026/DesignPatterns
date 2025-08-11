package main

import (
	"fmt"
)

//payment interface has pay method
type Payment interface {
	Pay(amount float64) (string, error)
}

//upi payment struct implementing payment interface pay methof
type UPIPayment struct{}
func (u *UPIPayment) Pay(amount float64) (string, error) {
	return fmt.Sprintf("Paying by UPI ₹%.2f", amount), nil
}

// card payment struct -> payment interface pay methid
type CardPayment struct{}
func (u *CardPayment) Pay(amount float64) (string, error) {
	return fmt.Sprintf("Paying by Card ₹%.2f", amount), nil
}

// net banking struct implementing payment interface pay method
type NetBankingPayment struct{}
func (u *NetBankingPayment) Pay(amount float64) (string, error) {
	return fmt.Sprintf("Paying by NetBanking ₹%.2f", amount), nil
}

//factory function
//cliet can specify method by interacting with this function by passing method as a string
//client dont need to worry about the complex instance of object creation in main
func getPaymentMethod(method string) (Payment){
	switch method{
		case "upi":
			return &UPIPayment{}
		case "card":
			return &CardPayment{}
		case "netbanking":
			return  &NetBankingPayment{}
		default:
			return nil
	}
}


func main(){
	//client/app
	// different methods
	methods := []string{"upi", "card", "netbanking"}
	// range over all the methods, and calling pay function implemented
	for _, method := range methods{
		p:= getPaymentMethod(method)
		fmt.Println(p.Pay(2315))
	}
}

//FLOW: Client interacts with;& Factory interacts with It creates corressponding object & returns to client
