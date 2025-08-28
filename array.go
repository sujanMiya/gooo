package main
import "fmt"
var a[]int = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10};
func main(){
	fmt.Println("The length of the array is:", a);
fmt.Print("The array is: ");
for i := 0; i < len(a); i++ {
	fmt.Print(a[i], " ");
}
fmt.Println();
fmt.Print("The array in reverse order is: ");
}