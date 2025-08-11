package main

import (
	"fmt"
	"sync"
)

type Config struct {
	AppName string
	Port string
}

// instance variable to hold only one config instance, returning type *Config
var instance *Config

// for thread safety, it internall uses mutex lock,
// it ensures instance banega, bas 1 time , even with multiple goroutines
var once sync.Once

// func to get instance
func getInstance() *Config{
	 // once.Do to prevent from race conditions
	 //Do calls the function f if and only if Do is being called for the first time for this instance of [Once]
     once.Do(func ()  {
		instance = &Config{
			AppName: "Epifi",
			Port: "8080",
		}
	 })
	 return instance
}


func main(){

	 // creating multiple instance c1 anf c2;
     c1 := getInstance()
	 c2 := getInstance()

	 // both instance point to same object, even after creating multiple instance, so it returns true
	 fmt.Println(c1==c2);
	 fmt.Println(c1.AppName);
	 fmt.Println(c2.AppName);
}