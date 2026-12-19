package main

import (
	"fmt"
	"math/cmplx"
)

var c, python, java bool
var d bool = true

// k := 7 -> error - only inside the function not outside function

var (
	ToBe bool = false
	MaxInt uint64 = 1 << 64 - 1
	z complex128 = cmplx.Sqrt(-5 + 12i)
)

func variable() {
	//  when u want initialize the value 0
	var i int 

	//  when u know the value
	y := 1
	var k = 7

	var m string = "jane"
	n := "hawking"

	fmt.Println(i, y, k, m, n, c, python, java)

	fmt.Printf("Type: %T Value: %v\n", ToBe, ToBe)
	fmt.Printf("Type: %T Value: %v\n", MaxInt, MaxInt)
	fmt.Printf("Type: %T Value: %v\n", z, z)

	var p int 
	var f float32
	var b bool
	var s string
	fmt.Printf("%v %v %v %q", p, f, b, s) // %q for print " "
}

/*
Data Types
1. basic -  int, string, bool
2. agreegate - array -> similar data, struct -> different data
3. Reference - pointer, slice, function, channel, maps
4. interfaces

int8, int16, int32, int64
uint8, uint16, uint34, uint64 
float32, float64
*/