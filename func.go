package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func test() (string, int) {
	return "John", 20
}

func function() {
	fmt.Printf("add %v \n", add(1, 2))
	name, age := test()
	fmt.Printf("test %v %v \n", name, age)
	fmt.Println("----------------------------函数部分结束----------------------------")
}
