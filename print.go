package main

import "fmt"

func print() {
	fmt.Println("----------------------------print---------------------------")
	fmt.Print("A")
	fmt.Print("B")
	fmt.Print("C")
	fmt.Print("A", "B", "C")
	var str = "golang"
	var info = struct {
		Name string
		Age  int
	}{Name: "John", Age: 20}
	fmt.Println("A", "B", "C")
	fmt.Println("")
	fmt.Printf("默认格式输出（最常用）%%v: %v", info)
	fmt.Println("")
	fmt.Printf("类似 %%v，但结构体会打印字段名 %%+v: %+v\n", info)
	fmt.Println("")
	fmt.Printf("以 Go 语法形式输出（可直接复制粘贴）%%#v: %#v\n", str)
	fmt.Printf("普通字符串 %%s: %s\n", str)
	fmt.Printf("字符串每个字节用十六进制表示（小写） %%x: %x\n", str)
	fmt.Printf("字符串每个字节用十六进制表示（大写） %%X: %X\n", str)
	fmt.Printf("带引号字符串，必要时会转义 %%q: %q\n", str)
	fmt.Printf("数字 %%d: %d\n", 10)
	fmt.Printf("9位数字 %%9d: %9d\n", 10)
	fmt.Printf("9位数字,用0补齐 %%09d: %09d\n", 10)
	fmt.Printf("数字 %%9.2f: %9.2f\n", 10.123456)
	fmt.Printf("bool %%t: %t\n", true)
	fmt.Printf("address %%p: %p\n", &str)
	// 转string
	// 保留两位小数
	fn := fmt.Sprintf("%.2f", 3.1415926535)
	fmt.Printf("%T: %s\n", fn, fn)
	// bool 转string 其他同理
	c := fmt.Sprintf("%t", true)
	fmt.Printf("%T: %s\n", c, c)
	fmt.Println("----------------------------print部分结束----------------------------")
}
