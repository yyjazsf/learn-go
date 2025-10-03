package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func dataType() {
	fmt.Println("----------------------------类型部分开始----------------------------")
	result := 0.1 + 0.2
	fmt.Printf("0.1 + 0.2 = %f\n", result)    // 0.300000
	fmt.Printf("0.1 + 0.2 = %.17f\n", result) // 0.29999999999999999
	// 基础类型
	var a int = 100
	var b float64 = 3.1415926535
	var c bool = true
	var d string = "hello"
	var e []int = []int{1, 2, 3}
	var f map[string]int = map[string]int{"a": 1, "b": 2, "c": 3}
	var g func() = func() {
		fmt.Println("hello")
	}
	fmt.Println(a, b, c, d, e, f, g)

	var h int8 = 100   // -128 ~ 127
	var i int16 = 100  // -32768 ~ 32767
	var j int32 = 100  // -2147483648 ~ 2147483647
	var k int64 = 100  // -9223372036854775808 ~ 9223372036854775807
	var l uint8 = 100  // 0 ~ 255
	var m uint16 = 100 // 0 ~ 65535
	var n uint32 = 100 // 0 ~ 4294967295
	var o uint64 = 100 // 0 ~ 18446744073709551615
	fmt.Println(h, i, j, k, l, m, n, o)
	var p float32 = 3.1415926535 // 32位浮点数
	var q float64 = 3.1415926535 // 64位浮点数 64位系统 默认
	fmt.Printf(`
%T: %f,
%T: %f
`, p, p, q, q)
	var r complex64 = 3.1415926535  // 64位复数
	var s complex128 = 3.1415926535 // 128位复数
	fmt.Println(r, s)
	var t byte = 255   // 8位整数 0 ~ 255
	var u rune = 99999 // 32位整数 -2147483648 ~ 2147483647
	fmt.Println("byte:", t, "rune:", u)
	var v bool = true
	fmt.Println(v)
	var w string = "c:\\Users\\admin\\\"Program Files\"\\bat.exe"
	fmt.Println(w)
	var x []int = []int{1, 2, 3}
	fmt.Println(x)
	var y map[string]int = map[string]int{"a": 1, "b": 2, "c": 3}
	fmt.Println(y)

	str1 := "string " +
		"string1 " +
		"string2 "
	fmt.Println(str1)

	str2 := `
	function test() {
		return "test"
	}
	`
	fmt.Printf("string.Contains: %v\n", strings.Contains(str2, "test"))
	arr := strings.Split(str2, "\n")
	var result1 []string
	for _, v := range arr {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			result1 = append(result1, trimmed)
		}
	}
	fmt.Println(strings.Join(result1, ";"))

	language := []string{"zh-CN", "en-US"}
	fmt.Println(strings.Join(language, ";"))

	fmt.Printf("string.Prefix: %v\n", strings.HasPrefix("User-xxx", "User-"))
	fmt.Printf("string.Suffix: %v\n", strings.HasSuffix("User-xxx", "xxx"))
	fmt.Printf("string.Index: %v\n", strings.Index("User-xxx", "x"))
	fmt.Printf("string.LastIndex: %v\n", strings.LastIndex("User-xxx", "x"))
	fmt.Printf("string.Replace: %v\n", strings.Replace("User-xxx", "x", "y", 1))
	fmt.Printf("string.ReplaceAll: %v\n", strings.ReplaceAll("User-xxx", "x", "y"))
	fmt.Printf("string.Count: %v\n", strings.Count("User-xxx", "x"))
	fmt.Printf("string.Repeat: %v\n", strings.Repeat("0", 2))

	fmt.Println(`----数组和切片----`)
	// 数组 - 固定长度,
	// 值类型,
	// 只有长度没有容量,
	// 值传递(copy),
	// 默认值是0
	arr1 := [3]int{1, 2, 3}
	// 数组：长度是类型的一部分
	// [3]int 和 [5]int 是完全不同的类型
	// [3]int 和 []int 也是不同的类型

	// 切片 - 动态长度,
	// 引用类型,
	// 有长度和容量,
	// 引用传递,
	// 默认值是nil
	arr2 := []int{1, 2, 3}
	fmt.Printf("arr1: %T, arr2: %T\n", arr1, arr2)
	fmt.Println(`----------------------------byte----------------------------`)
	byteStr := 'a'
	byteCn := '中'
	fmt.Println(byteStr) // ascii 编码
	fmt.Println(byteCn)  // utf-8 编码
	str := "你好 hello"
	// for 是 byte 类型-处理ascii编码
	for i := 0; i < len(str); i++ {
		fmt.Printf("%v(%c)\n", str[i], str[i])
	}
	// for range 是 rune 类型-处理utf-8编码
	for _, v := range str {
		fmt.Printf("%v(%c)\n", v, v)
	}
	fmt.Println(`----------------------------string----------------------------`)
	// 修改字符串必须先转换为[]rune或[]byte
	str3 := "您好 hello"
	str3Rune := []rune(str3)
	str3Rune[0] = '我'
	fmt.Println(string(str3Rune))
	// 对于UTF-8字符，应该使用[]rune而不是[]byte
	// []byte会将UTF-8字符拆分成多个字节
	str3Byte := []byte(str3)
	fmt.Printf("[]byte长度: %d, 内容: %v\n", len(str3Byte), str3Byte)
	// 中文字符'你'在UTF-8中占用3个字节: [228, 189, 160]
	str3Byte[0] = 228 // UTF-8编码的第一个字节
	str3Byte[1] = 189 // UTF-8编码的第二个字节
	str3Byte[2] = 160 // UTF-8编码的第三个字节
	fmt.Println("修改后的[]byte:", string(str3Byte))
	fmt.Println(`----------------------------convert----------------------------`)
	str4 := "-1234567890"
	num, err1 := strconv.Atoi(str4)
	num2, err2 := strconv.ParseInt(str4, 10, 64)
	fmt.Printf("%T: %v, %T: %v, err1: %v, err2: %v\n", num, num, num2, num2, err1, err2)
	num3 := 1234567890
	str5 := strconv.Itoa(num3)
	fmt.Printf("%T: %v\n", str5, str5)
	// num4 := float64(num2) + 1.1
	str6 := fmt.Sprintf("%d", 11111)
	fmt.Printf("%T: %v\n", str6, str6)

	strconv.ParseBool("true")
	strconv.ParseFloat("1.1", 64)
	strconv.ParseInt("1", 10, 64)
	strconv.ParseUint("1", 10, 64)
	strconv.ParseComplex("1", 64)

	// string convert to int
	str7 := "1234567890"
	num7, err := strconv.Atoi(str7)
	fmt.Printf("%T: %v, err: %v\n", num7, num7, err)

	// string convert to float
	str9 := "1.1"
	num9, err := strconv.ParseFloat(str9, 64)
	fmt.Printf("%T: %v, err: %v\n", num9, num9, err)

	// string convert to bool
	str10 := "true"
	num10, err := strconv.ParseBool(str10)
	fmt.Printf("%T: %v, err: %v\n", num10, num10, err)

	// string convert to complex
	str11 := "1.1"
	num11, err := strconv.ParseComplex(str11, 64)
	fmt.Printf("%T: %v, err: %v\n", num11, num11, err)

	// string convert to time
	str12 := "2021-01-01"
	time1, err := time.Parse("2006-01-02", str12)
	fmt.Printf("%T: %v, err: %v\n", time1, time1, err)

	// string convert to map
	str13 := "{\"name\":\"John\",\"age\":20}"
	map1 := make(map[string]interface{})
	err = json.Unmarshal([]byte(str13), &map1)
	fmt.Printf("%T: %v, err: %v\n", map1, map1, err)

	// string convert to slice
	str14 := "[1,2,3]"
	slice1 := make([]interface{}, 0)
	err = json.Unmarshal([]byte(str14), &slice1)
	fmt.Printf("%T: %v, err: %v\n", slice1, slice1, err)

	// string convert to struct
	str15 := "{\"name\":\"John\",\"age\":20}"
	struct1 := make(map[string]interface{})
	err = json.Unmarshal([]byte(str15), &struct1)
	fmt.Printf("%T: %v, err: %v\n", struct1, struct1, err)

	// string convert to json
	str16 := "{\"name\":\"John\",\"age\":20}"
	// []uint8 其实是 json字符串
	json1, err := json.Marshal(str16)
	fmt.Printf("%T: %s, err: %v\n", json1, json1, err)

	// int convert to string
	str8 := strconv.Itoa(1234567890)
	fmt.Printf("%T: %v\n", str8, str8)

	fmt.Println(`----------------------------类型部分结束----------------------------`)
}
