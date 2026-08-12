package test

import (
	"fmt"
	"time"
)

func Run() {
	for i := 0; ; i++ {
		fmt.Println(i)
		time.Sleep(time.Second)
	}
}
