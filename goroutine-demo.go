package main

import (
	"fmt"
	"sync"
	"time"
)

// 并行机制详解
func parallelMechanism() {
	fmt.Println("----------------------------Go并行机制详解---------------------------")

	// 1. 基本 goroutine 示例
	fmt.Println("1. 基本 goroutine 示例:")
	go sayHello("World")
	go sayHello("Go")
	time.Sleep(100 * time.Millisecond) // 等待 goroutine 完成

	// 2. 使用 channel 进行通信
	fmt.Println("\n2. Channel 通信示例:")
	ch := make(chan string, 2)
	go sendMessage(ch, "Hello")
	go sendMessage(ch, "Goroutine")
	// 会随机输出Hello或Goroutine
	fmt.Println(<-ch)
	fmt.Println(<-ch)

	// 3. 并发 vs 并行
	fmt.Println("\n3. 并发 vs 并行:")
	concurrentExample()

	// 4. WaitGroup 等待多个 goroutine
	fmt.Println("\n4. WaitGroup 示例:")
	waitGroupExample()

	// 5. 协程池模式
	fmt.Println("\n5. 协程池模式:")
	workerPoolExample()
	// 6. 改进的并行求和
	fmt.Println("\n6. 改进的并行求和:")
	sumSliceParallel([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})

	// 7. 使用select实现多路复用
	fmt.Println("\n7. 使用select实现多路复用:")
	selectExample()

	fmt.Println("----------------------------Go并行机制详解结束----------------------------")
}

// 基本 goroutine 函数
func sayHello(name string) {
	fmt.Printf("Hello %s from goroutine!\n", name)
}

// Channel 通信
func sendMessage(ch chan<- string, msg string) {
	ch <- msg
}

// 并发示例
func concurrentExample() {
	start := time.Now()

	// 串行执行
	serialSum := 0
	for i := 0; i < 1000000; i++ {
		serialSum += i
	}
	serialTime := time.Since(start)

	// 并发执行（虽然这个例子中并发可能更慢，因为任务太小）
	start = time.Now()
	ch := make(chan int, 2)

	go func() {
		sum := 0
		for i := 0; i < 500000; i++ {
			sum += i
		}
		ch <- sum
	}()

	go func() {
		sum := 0
		for i := 500000; i < 1000000; i++ {
			sum += i
		}
		ch <- sum
	}()

	concurrentSum := <-ch + <-ch
	concurrentTime := time.Since(start)

	fmt.Printf("串行结果: %d, 耗时: %v\n", serialSum, serialTime)
	fmt.Printf("并发结果: %d, 耗时: %v\n", concurrentSum, concurrentTime)
}

// WaitGroup 示例
func waitGroupExample() {
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1) // 增加等待计数
		go func(id int) {
			defer wg.Done() // 完成时减少计数
			fmt.Printf("Worker %d 正在工作...\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("Worker %d 完成工作\n", id)
		}(i)
	}

	wg.Wait() // 等待所有 goroutine 完成
	fmt.Println("所有 worker 都完成了!")
}

// 协程池模式
func workerPoolExample() {
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	// 启动 3 个 worker
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// 发送5个任务
	for j := 1; j <= 5; j++ {
		// 向jobs channel中发送int类型的数据
		jobs <- j
	}
	close(jobs)

	// 收集结果
	for a := 1; a <= 5; a++ {
		// 从results channel中接收int类型的数据
		result := <-results
		fmt.Printf("任务结果: %d\n", result)
	}
}

// Worker 函数
// 只读channel，只能接收数据 jobs <-chan int 从chan中接收int类型的数据
// 只写channel，只能发送数据 results chan<- int 向chan中发送int类型的数据
func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("Worker %d 开始处理任务 %d\n", id, j)
		time.Sleep(500 * time.Millisecond) // 模拟工作
		fmt.Printf("Worker %d 完成任务 %d\n", id, j)
		// 向results channel中发送int类型的数据
		results <- j * 2
	}
}

// 改进的并行求和（使用 WaitGroup）
func sumSliceParallel(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	if len(nums) <= 1000 { // 小数据量直接串行
		// 串行求和
		return sumSlice2(nums)
	}

	var wg sync.WaitGroup
	ch := make(chan int, 2)

	mid := len(nums) / 2

	wg.Add(2)

	go func() {
		defer wg.Done()
		ch <- sumSlice2(nums[:mid])
	}()

	go func() {
		defer wg.Done()
		ch <- sumSlice2(nums[mid:])
	}()

	go func() {
		wg.Wait()
		close(ch)
	}()

	sum := 0
	for partialSum := range ch {
		sum += partialSum
	}

	return sum
}

// Select 语句示例
func selectExample() {
	println(`--------------------------------
多路复用：可以同时监听多个channel
非阻塞：使用 default 可以实现非阻塞操作,没有default会一直等待,直到满足一个case(这就是阻塞)
随机选择：如果有多个case同时满足，会随机选择一个
超时控制：可以设置超时时间
--------------------------------`)
	fmt.Println("Select 语句示例:")

	// 1. 基本 select 用法
	basicSelectExample()

	// 2. 带超时的 select
	selectWithTimeout()

	// 3. 非阻塞 select
	nonBlockingSelect()

	// 4. 多 channel 监听
	multiChannelSelect()
}

// 基本 select 示例
func basicSelectExample() {
	fmt.Println("1. 基本 select 示例:")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "来自 ch1 的消息"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "来自 ch2 的消息"
	}()

	// 使用 select 监听两个 channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Printf("接收到: %s\n", msg1)
		case msg2 := <-ch2:
			fmt.Printf("接收到: %s\n", msg2)
		}
	}
}

// 带超时的 select
func selectWithTimeout() {
	fmt.Println("\n2. 带超时的 select 示例:")

	ch := make(chan string)

	go func() {
		time.Sleep(2 * time.Second) // 模拟慢操作
		ch <- "延迟消息"
	}()

	select {
	case msg := <-ch:
		fmt.Printf("接收到消息: %s\n", msg)
	case <-time.After(1 * time.Second):
		fmt.Println("操作超时!")
	}
}

// 非阻塞 select
func nonBlockingSelect() {
	fmt.Println("\n3. 非阻塞 select 示例:")

	ch := make(chan string)

	// 尝试发送（非阻塞）
	select {
	case ch <- "消息":
		fmt.Println("消息发送成功")
	default:
		fmt.Println("channel 已满，无法发送")
	}

	// 尝试接收（非阻塞）
	select {
	case msg := <-ch:
		fmt.Printf("接收到: %s\n", msg)
	default: // 没有default,会一直等待,直到满足一个case(这就是阻塞)
		fmt.Println("没有消息可接收")
	}
}

// 多 channel 监听
func multiChannelSelect() {
	fmt.Println("\n4. 多 channel 监听示例:")

	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	// 启动多个 goroutine 发送数据
	go func() {
		for i := 1; i <= 3; i++ {
			ch1 <- i * 10
			time.Sleep(100 * time.Millisecond)
		}
		close(ch1)
	}()

	go func() {
		for i := 1; i <= 3; i++ {
			ch2 <- i * 20
			time.Sleep(150 * time.Millisecond)
		}
		close(ch2)
	}()

	go func() {
		for i := 1; i <= 3; i++ {
			ch3 <- i * 30
			time.Sleep(200 * time.Millisecond)
		}
		close(ch3)
	}()

	// 监听多个 channel
	ch1Closed := false
	ch2Closed := false
	ch3Closed := false

	for !ch1Closed || !ch2Closed || !ch3Closed {
		select {
		case val, ok := <-ch1:
			if ok {
				fmt.Printf("ch1: %d\n", val)
			} else {
				ch1Closed = true
				// fmt.Println("ch1 已关闭")
			}
		case val, ok := <-ch2:
			if ok {
				fmt.Printf("ch2: %d\n", val)
			} else {
				ch2Closed = true
				// fmt.Println("ch2 已关闭")
			}
		case val, ok := <-ch3:
			if ok {
				fmt.Printf("ch3: %d\n", val)
			} else {
				ch3Closed = true
				// fmt.Println("ch3 已关闭")
			}
		}
	}
}
