package main;
import "fmt";
func main() {
	// var arr = [6]string{"This", "Is", "Nice", "Slice", "Example", "In Go"};
	// var slice1 = arr[1:4]; // slice from index 1 to 3
	// fmt.Println("Original array:", arr);
	// fmt.Println("Sliced array:", slice1);
	// slice2 := slice1[2:3]; // slice from index 1 to 2 of slice1
	// fmt.Println("Sliced array 2:", slice2);
	// fmt.Println("Length of slice1:", len(slice1));
	// fmt.Println("Capacity of slice1:", cap(slice1));
	s := make([]int, 5); // create a slice of integers with length 5
	s[0] = 10; // assign value to the first element
	fmt.Println("Slice s:", s);
	fmt.Println("Length of slice s:", len(s));
	fmt.Println("Capacity of slice s:", cap(s));
}