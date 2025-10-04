package main

func main() {
	print()
	constant()
	dataType()
	function()
	file()
	// server()
	calc()
	conditionalControl()
	parallelMechanism()

	// 等待中断信号以优雅地关闭服务器
	// c := make(chan os.Signal, 1)
	// signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	// <-c
	// fmt.Println("服务器正在关闭...")
}
