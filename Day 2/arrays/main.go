package main

import "fmt"

func main() {

	var arr [4]int
	fmt.Print(arr)
	// len of the array
	// no. of elements
	print("\n")
	fmt.Print(len(arr))
	print("\n")
	// update value
	arr[0] = 9
	fmt.Print(arr)

	// initialization
	arr2 := [3]int{1, 2, 3}
	fmt.Println(arr2)

	// 2d array

	arr3 := [3][2]int{{1, 2}, {2, 3}, {3, 3}}

	fmt.Println(arr3)

	fmt.Println(len(arr3[0])) //col size

}
