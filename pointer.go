package main;
import "fmt";

func main() {
	var a = 5;
	var b = &a; // b is a pointer to a
	fmt.Println("The value of a is:", a);
	fmt.Println("The value of b is:", b);
	fmt.Println("The value pointed to by b is:", *b); // dereferencing b
	*b = 10; // changing the value of a through b
	fmt.Println("The new value of a is:", a);
	fmt.Println("The new value pointed to by b is:", *b);
}