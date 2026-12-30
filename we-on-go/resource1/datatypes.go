package main
import "fmt"

func main(){
	// uint unsigned integer -> defaults to = unint32, uint64  | uint also has uint8, uint16, uintptr
	// int  signed integer   -> defaults to = int32, int64     | int also has int8, int16
	// float32 / float64
	// byte -> equivalent to int8 -> store number of character -> represents a Unicode code point
	// rune -> equivalent to int32
	// bool
	// string
	// nil -> undefined or NULL
	// complex64 / complex128


	// declaring a variable in Go: var <variable_name> <datatype> = <value>
	var x string = "hello world" // if x is uninitialized - defaults to empty string
	fmt.Println(x)
}