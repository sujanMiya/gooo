package main;
import "fmt";
var a int = 10;
const p = 20;
func outer() func() {
	money := 100;
	age := 30;
	fmt.Println("The outer function is called with money =", money, "and age =", age);
	show :=	func(){
		money = money+a+p;
		fmt.Println("The total money is", money);
	}
	return show;
}
func call(){
	nca1 := outer();
	nca1();
	nca1();
	nca2 := outer();
	nca2();
	nca2();
}
func init() {
	fmt.Println("The init function is called");
}
func main() {
	call();
	fmt.Println("The main function is called");
	show := outer();
	show();
	fmt.Println("The main function ends");
}