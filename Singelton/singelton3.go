package main

import (
	"fmt"
	"sync"
)


type DbConfig struct{
	dsn string
}

var singleinstanceofdb *DbConfig

//sync is a struct
var once  sync.Once

func getSingleInstanceofdb() *DbConfig {
	once.Do(func ()  {
		fmt.Println("Instance created")
		singleinstanceofdb = &DbConfig{dsn: "user@passwrord"}
	})

	return singleinstanceofdb
}


func main() {
	var wg sync.WaitGroup
	for i:=0;i<100;i++{
		wg.Add(1)
		go func ()  {
			instance:= getSingleInstanceofdb()
			//printing instance
			fmt.Println(instance)
			//prints instance addreess
			println(instance)
			wg.Done()
		}()
		
	}
	wg.Wait()
}