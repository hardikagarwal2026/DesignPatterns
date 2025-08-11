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
var lock1 = sync.Mutex{}

func getSingleInstanceofdb() *DbConfig {
	if(singleinstanceofdb == nil){
		lock1.Lock()
		defer lock1.Unlock()

		if(singleinstanceofdb == nil){
			fmt.Println("Db instance Created")
			singleinstanceofdb = &DbConfig{dsn: "user@passwrord"}
		}else{
			fmt.Println("DB Instance already Created")
		}

	}else{
		fmt.Println("DB Instance Already Created")
	}
	return singleinstanceofdb
}


func main() {
	var wg sync.WaitGroup
	for i:=0;i<100;i++{
		wg.Add(1)
		go func ()  {
			getSingleInstanceofdb()
			wg.Done()
		}()
		
	}
	wg.Wait()
}