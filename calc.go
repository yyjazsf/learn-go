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

	sliceSumExamples()

	fmt.Println(degreesCelsius(100))
	fmt.Println(degreesFahrenheit(40))

	fmt.Println("----------------------------calc部分结束----------------------------")
}

// 函数定义不能嵌套
// 华氏度转摄氏度
func degreesCelsius(f float64) float64 {
	return (f - 32) * 5 / 9
}

// 摄氏度转华氏度
func degreesFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

// 切片求和的不同实现方式
func sliceSumExamples() {
	fmt.Println("----------------------------切片求和示例---------------------------")

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("原始切片: %v\n", nums)

	// 方法1: 传统for循环
	sum1 := sumSlice1(nums)
	fmt.Printf("方法1 (传统for循环): %d\n", sum1)

	// 方法2: for-range循环
	sum2 := sumSlice2(nums)
	fmt.Printf("方法2 (for-range循环): %d\n", sum2)

	// 方法3: 递归
	sum3 := sumSlice3(nums)
	fmt.Printf("方法3 (递归): %d\n", sum3)

	// 方法4: 并行计算
	sum4 := sumSlice4(nums)
	fmt.Printf("方法4 (并行计算): %d\n", sum4)

	// 方法5: 泛型实现
	sum5 := sumSlice5(nums)
	fmt.Printf("方法5 (泛型): %d\n", sum5)

	// 浮点数切片示例
	floats := []float64{1.1, 2.2, 3.3, 4.4, 5.5}
	sumFloat := sumSlice5(floats)
	fmt.Printf("浮点数切片求和: %.2f\n", sumFloat)

	fmt.Println("----------------------------切片求和示例结束----------------------------")
}

// 方法1: 传统for循环
func sumSlice1(nums []int) int {
	sum := 0
	for i := 0; i < len(nums); i++ {
		sum += nums[i]
	}
	return sum
}

// 方法2: for-range循环（推荐）
func sumSlice2(nums []int) int {
	sum := 0
	for _, num := range nums {
		sum += num
	}
	return sum
}

// 方法3: 递归实现
func sumSlice3(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	return nums[0] + sumSlice3(nums[1:])
}

// 方法4: 使用goroutine并行计算
func sumSlice4(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	if len(nums) == 1 {
		return nums[0]
	}

	mid := len(nums) / 2
	ch := make(chan int, 2)

	go func() {
		ch <- sumSlice4(nums[:mid])
	}()

	go func() {
		ch <- sumSlice4(nums[mid:])
	}()

	return <-ch + <-ch
}

// 方法5: 泛型实现（Go 1.18+）
func sumSlice5[T int | float64](nums []T) T {
	var sum T
	for _, num := range nums {
		sum += num
	}
	return sum
}
