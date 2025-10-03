package main

import (
	"fmt"
	"math"
)

func calc() {
	fmt.Println("----------------------------calc---------------------------")
	a := 10
	b := 3
	fmt.Println(a + b)
	fmt.Println(a - b)
	fmt.Println(a * b)
	// 注意：整数除法会舍去小数部分
	fmt.Println(a / b)
	fmt.Println(a % b)
	c := 10.0
	d := 3.0
	fmt.Println(c + d)
	fmt.Println(c - d)
	fmt.Println(c * d)
	fmt.Println(c / d)
	// 注意：浮点数不支持取模运算，需要使用 math.Mod 函数
	// fmt.Println(c % d) // 这行会报错
	fmt.Println(math.Mod(c, d))

	// python 结果不一样, js和go一样
	fmt.Printf("-10 %% 3 = %v\n", -10%3) // -10 = (-3) * 3 + (-1)  -1
	fmt.Printf("10 %% -3 = %v\n", 10%-3) // 10 = (-3) * (-3) + 1  1

	// e := 1
	// e = e++  // go 中 i++ i--只能独立使用

	a += 10
	a -= 1
	a *= 1
	a /= 1
	a %= 1
	fmt.Println(a)

	fmt.Println(a == b)
	fmt.Println(a != b)
	fmt.Println(a > b)
	fmt.Println(a < b)
	fmt.Println(a >= b)
	fmt.Println(a <= b)

	// 逻辑运算符
	fmt.Println((a == b) && (a > b) || !(a < b))

	a = 1
	b = 2
	// 位运算
	fmt.Println(a & b)
	fmt.Println(a | b)
	fmt.Println(a ^ b)
	fmt.Println(a &^ b)
	fmt.Println(a << b)
	fmt.Println(a >> b)

	fmt.Println("----------------------------calc部分结束----------------------------")
}
