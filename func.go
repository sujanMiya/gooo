package main

import (
	"fmt"
	"sujan/fun"
);
func add(a int, b int) (int, int) {
	var sum= a + b;
	var mul = a * b;
	return sum, mul;
}
func main(){
var a = 5;
var b = 10;
var result, mul = add(a, b);
fmt.Println("The sum of", a, "and", b, "is:", result);
fmt.Println("The multiplication of", a, "and", b, "is:", mul);
var p = fun.Add(3, 4);
fmt.Println("The sum of 3 and 4 is:", p);
}