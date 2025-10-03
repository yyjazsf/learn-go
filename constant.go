package main

import "fmt"

const globalConst = 100

// error
// ddd := 1

func pi() {
	// 变量定义
	var PI = 3.14
	PI = 0
	var a, b, c, d int
	a, b, c, d = 1, 2, 3, 4
	var (
		name = "John"
		age  = 20
		sex  = "male"
	)
	var (
		address string
		phone   string
	)
	v := 3.1415926535
	z, x, s := "z", "x", "s"
	address, phone = "Beijing", "1234567890"
	fmt.Println(PI, a, b, c, d, name, age, sex, address, phone, globalConst, v, z, x, s)
}

func constant() {
	pi()
	// 常量定义
	const (
		PI   = 3.14
		URL  = "https://www.google.com"
		NAME = "John"
	)
	fmt.Println(PI, URL, NAME, globalConst)

	// 相同值常量
	const (
		n1 = 100
		n2
		n3
	)
	fmt.Println(n1, n2, n3)

	// 自增常量 0,1,2
	const (
		id1 = iota
		id2
		id3
	)
	fmt.Println(id1, id2, id3)

	const (
		a = iota
		b = 100
		c = iota
		d
	)
	fmt.Println(a, b, c, d)

	fmt.Println("----------------------------常量部分结束----------------------------")
}
