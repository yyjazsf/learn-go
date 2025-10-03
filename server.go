package main

import (
	"fmt"
	"net/http"
	"os"
)

func server() {
	fmt.Println("----------------------------server---------------------------")

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 读取upload 文件夹,并返回文件列表
		files, err := os.ReadDir("upload")
		if err != nil {
			fmt.Fprintf(w, "Error reading upload directory: %v", err)
			return
		}
		for _, file := range files {
			fmt.Fprintf(w, "%s\n", file.Name())
		}
	})

	println("server is running on port http://localhost:8080")

	// 直接启动服务器，这会阻塞主线程
	http.ListenAndServe(":8080", mux)
	fmt.Println("----------------------------server部分结束----------------------------")
}
