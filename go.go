package main

import (
	"fmt"
	"time"
) 
var a = 10
const p = 44
func helloPrint(num int){
	fmt.Println("Hello number ", num)
}
func main(){
	go helloPrint(1)
	go helloPrint(2)
	go helloPrint(3)
	go helloPrint(4)
	go helloPrint(5)
	fmt.Println(a, "       ", p )
	time.Sleep(5 * time.Second)
}