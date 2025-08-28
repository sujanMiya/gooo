package main;
import "fmt";
func processOperation(a int, b int, op func(x int , y int)) {
	op(a, b);
}
func add(a int, b int)  {
	z := a * b;
	fmt.Println("The multiplication of", a, "and", b, "is", z);
}
func main(){
processOperation(3, 4, add);
}
func init() {
	fmt.Println("The multiplication of");
}