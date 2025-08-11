package main

import "fmt"

//interface, client onlyu know about this
type Shape interface{
	Draw()
}

//Factory Products
// if we want to add new products, then we can new structs and implement interface methods
type Circle struct{}
func (c Circle)Draw(){ 
	fmt.Println("Drawing a circle")
}

type Rectangle struct{}
func (r Rectangle) Draw(){
	fmt.Println("Drawing a Rectangle")
}


//Factory Method, it takes the shapetype and return the corresponding struct
func ShapeFactory(shapeType string) Shape{
	switch shapeType{
	case "circle":
		return Circle{}
	case "rectangle":
		return Rectangle{}
	default:
		return nil
	}
}

func main(){
	//client only have idea about shapes, it gives shape, goes to factory
	// function and then it returns the required shape
	//it returns Circle struct
	Shape1 := ShapeFactory("circle")
	Shape1.Draw()

	Shape2 := ShapeFactory("rectangle")
	Shape2.Draw()

}
