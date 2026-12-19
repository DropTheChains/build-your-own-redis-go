package main

import (
	"fmt"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	//

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	defer l.Close()
	// 如果希望一个连接断开后依旧可以继续监听 需要把Accept 放在循环中
	// 令服务继续等待下一次客户端连接

	for {
		conn, err := l.Accept()

		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			continue
		}

		localAddr := conn.LocalAddr().String()
		fmt.Println("Listening on", localAddr)
		fmt.Println("Client connected: ", conn.RemoteAddr().String())

		buf := make([]byte, 1024)
		// 从客户端不断地 循环接收 数据
		for {
			n, err := conn.Read(buf)

			if err != nil { // 如果循环读取数据出现错误 退出循环
				fmt.Println("Error reading from connection: ", err.Error())
				break
			}
			// 循环读取数据后 无论读取什么 都返回 +PONG\r\n
			fmt.Printf("Received: %q | Length: %d\n", buf[:n], n)

			_, err = conn.Write([]byte("+PONG\r\n"))

			if err != nil {
				fmt.Println("Error writing to connection: ", err.Error())
				break
			}
		}
		conn.Close()
		fmt.Println("Client disconnected: ", conn.RemoteAddr().String())
	}

}
