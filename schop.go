package main;
import "fmt";
var (
	a = 6;
	b = 7;
)
func add(x int, y int) {
	z := x + y;
	fmt.Println("The sum of", x, "and", y, "is:", z);
}
func main() {
	p := 30;
	q := 40;
	add(p, q);
	add(a, b);
	add(a, p);
}