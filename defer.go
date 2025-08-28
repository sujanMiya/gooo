package main

import (
	"fmt";
)
func a(){
	i := 0;
	fmt.Println("First", i);
	defer fmt.Println("Secound ", i);
	i = i+1;
	fmt.Println("third", i);
defer fmt.Println("Fourth", i);
return
}
func calculate(a int, b int)(s int){
	fmt.Println("In calculate", s);
	defer func (){
		s = s + 10;
		fmt.Println("Defer in calculate", s);	
	}();
return;
}
func call(a int, b int)(s int){
	s = a + b;
	return;
}
func main(){
	// a();
	calculate(1, 2);
	// result := call(1, 2);
	// fmt.Println("Result is", result);
}