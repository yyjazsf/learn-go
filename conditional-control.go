package main

import "fmt"

func conditionalControl() {
	fmt.Println("----------------------------conditionalControl---------------------------")
	a := 1
	b := 2
	if a > b {
		fmt.Println("a>b")
	} else if a < b {
		fmt.Println("a<b")
	} else {
		fmt.Println("a==b")
	}

	switch a {
	case 1:
		fmt.Println("a=1")
	case 2, 100:
		fmt.Println("a=2 or a=10")
	default:
		fmt.Println("a=3")
	}
	age := 20
	switch {
	case age < 18:
		fmt.Println("age<18")
	case age >= 18 && age < 60:
		fmt.Println("age>=18 and age<60")
		// 穿透,会执行下一个case
		fallthrough
	case age >= 60:
		fmt.Println("age>=60")
	default:
		fmt.Println("age=0")
	}

	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}
	arr := []int{1, 2, 3, 4, 5}
	for _, v := range arr {
		if v > 1 && v < 3 {
			continue
		}
		if v > 4 {
			break
		}
		fmt.Println(v)
	}

	i := 10.0
	for {
		fmt.Println(i)
		i--
		if i < 7.0 {
			break
		}
	}

	println("--------------------------------")
	// 演示普通break vs 带标签的break的区别

	// 1. 普通break - 只跳出内层循环
	fmt.Println("=== 普通break演示 ===")
	for i := 0; i < 3; i++ {
		fmt.Printf("外层循环 i=%d\n", i)
		for j := 0; j < 3; j++ {
			fmt.Printf("  内层循环 j=%d\n", j)
			if j == 1 {
				fmt.Println("  遇到j==1，使用普通break跳出内层循环")
				break //! 只跳出内层循环，外层循环继续
			}
		}
		fmt.Printf("外层循环 i=%d 继续\n", i)
	}

	fmt.Println("\n=== 带标签的break演示 ===")
	// 2. 带标签的break - 跳出指定标签的循环
outer:
	for i := 0; i < 3; i++ {
		fmt.Printf("外层循环 i=%d\n", i)
		for j := 0; j < 3; j++ {
			fmt.Printf("  内层循环 j=%d\n", j)
			if j == 1 {
				fmt.Println("  遇到j==1，使用break outer跳出所有循环")
				break outer //! 跳出标签为outer的循环
			}
		}
		fmt.Printf("外层循环 i=%d 继续\n", i)
	}
	fmt.Println("outer标签循环结束")

loop:
	for {
		switch x := 1; x {
		case 1:
			break loop
		default:
			fmt.Println("x=0")
		}
	}

	fmt.Println("----------------------------conditionalControl部分结束----------------------------")
}
