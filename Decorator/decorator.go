package main

import "fmt"

//Component interface
//Any type implementing interface is of type Coffee
type Coffee interface{
	Cost() int
	Description() string
}

//base objects
type BasicCoffee struct{}
type SpecialCofee struct{}

func(b BasicCoffee)Cost()int{return 50}
func(b BasicCoffee)Description()string{return "basic coffee"}
func(s SpecialCofee)Cost()int{return 51}
func(s SpecialCofee)Description()string{return "special coffee"}


//base decorator -  composes object
type CoffeeDecorator struct{
	coffee Coffee     //cofee of type coffee
}
func(c CoffeeDecorator)Cost()int{return c.coffee.Cost()}
func(c CoffeeDecorator)Description()string{return c.coffee.Description()}

//Decorators
type MilkDecorator struct{
	CoffeeDecorator
}
type SugarDecorator struct{
	CoffeeDecorator
}

func(m MilkDecorator)Cost()int{return m.coffee.Cost() + 10}
func(m MilkDecorator)Description()string{return m.coffee.Description() + ",milk"}


func(m SugarDecorator)Cost()int{return m.coffee.Cost() + 20}
func(m SugarDecorator)Description()string{return m.coffee.Description() + ",sugar"}

func main(){
	var basiccoffee Coffee = BasicCoffee{}
	var specialcoffee Coffee = SpecialCofee{}

	//decoratig basic coffee with milk and then sugar
	basiccoffee = MilkDecorator{CoffeeDecorator{basiccoffee}}
	basiccoffee = SugarDecorator{CoffeeDecorator{basiccoffee}}
	fmt.Println(basiccoffee.Cost(), basiccoffee.Description())

	//decorating special coffee with milk and sugar
	specialcoffee = MilkDecorator{CoffeeDecorator{specialcoffee}}
	specialcoffee = SugarDecorator{CoffeeDecorator{specialcoffee}}
	fmt.Println(specialcoffee.Cost(), specialcoffee.Description())
}