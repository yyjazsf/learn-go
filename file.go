package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func file() {
	fmt.Println("----------------------------file---------------------------")

	// 先读取文件内容
	file, err := os.OpenFile("./upload/test.txt", os.O_RDONLY, 0644)
	if err != nil {
		fmt.Println("Error opening file for reading:", err)
		return
	}
	content, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("Error reading file:", err)
		file.Close()
		return
	}
	file.Close()
	fmt.Println("文件内容:", string(content))

	// 重新打开文件进行写入
	file, err = os.OpenFile("./upload/test.txt", os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("Error opening file for writing:", err)
		return
	}
	defer file.Close()
	str := string(content)
	str = strings.TrimSpace(str)
	if str == "" {
		str = "0"
	}

	count, err := strconv.Atoi(str)
	if err != nil {
		fmt.Println("Error converting content to int:", err)
		return
	}
	// 写入文件
	_, err = file.Write([]byte(strconv.Itoa(count + 1)))
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
	fmt.Println("文件写入成功!")

	fmt.Println("----------------------------file部分结束----------------------------")
}
