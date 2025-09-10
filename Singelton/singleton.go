package main

import(
	"fmt"
	"sync"
)

type ConfigManager struct {
	settings map[string]string
}

var once sync.Once           //type sync.Once ensures thread safety, will create only one instance even running on multiple goroutines
var instance *ConfigManager

func GetInstance() *ConfigManager{
	once.Do(func(){
		fmt.Println("Creating Instance")
		instance = &ConfigManager{
			settings: make(map[string]string),
		}
	})
	return instance
}

//for setting settings
func (c *ConfigManager)Set(key, value string){
	c.settings[key] = value
}

//Getter for settings
func(c *ConfigManager)Get(key string)string{
	return c.settings[key]
}

func main(){
	//First instance call
	cfg1 := GetInstance()
	cfg1.Set("host", "localhost")

	//second instance call use the same as first instance call
	cfg2 := GetInstance()
	fmt.Println(cfg2.Get("host"))    //instance2 also return localhost sset in instance1
}


