package main

import (
	"fmt"
	"sync"
)

//configurations of app , that we want to create only one instance
type ConfigAPP struct {
	AppName string
	Port string
}

// var to hold ek instance 
var singleinstance *ConfigAPP

// to lock , or for thread safety as we are dealing wit multiple goroutines
var lock =  sync.Mutex{}

// it gives a single instance
func getSingleInstance() *ConfigAPP{
	if singleinstance == nil {
		lock.Lock()
		defer lock.Unlock()
		if singleinstance == nil{
			fmt.Println("Creating Instance Of Config")
			singleinstance = &ConfigAPP{AppName: "Epifi", Port: "8080"}
		}else{
			fmt.Println("Instance already created")
		}

	}else {
		fmt.Println("Instance alreasdy created")
	}

	return singleinstance
}

func main(){
	var wg sync.WaitGroup
	for i:=0;i<5;i++{
		wg.Add(1)
		go func(){
			getSingleInstance()
			wg.Done()
		}()
		
	}

	//wait for all the workers to finish execution
	wg.Wait()
}