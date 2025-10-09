package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func read(conn *net.Conn) {
	//TODO In a continuous loop, read a message from the server and display it.
	println("Reading")

	reader := bufio.NewReader(*conn)
	for {
		msg, msgErr := reader.ReadString('\n')
		if msgErr == nil {
			fmt.Printf(msg)
		} else {
			fmt.Println("Read error ", msgErr)
		}

	}
}

func write(conn *net.Conn) {
	//TODO Continually get input from the user and send messages to the server.
	input := bufio.NewReader(os.Stdin)
	fmt.Println(1)
	for {
		fmt.Printf("Enter text: ")
		msg, msgErr := input.ReadString('\n')
		if msgErr == nil {
			fmt.Fprintln(*conn, msg)
		} else {
			fmt.Println("Write error", msgErr)
		}

	}
}

func main() {
	// Get the server address and port from the commandline arguments.
	// addrPtr := flag.String("ip", "127.0.0.1:8030", "IP:port string to connect to")
	// flag.Parse()
	// TODO Try to connect to the server
	// TODO Start asynchronously reading and displaying messages
	// TODO Start getting and sending user messages.

	// input := bufio.NewReader(os.Stdin)
	conn, _ := net.Dial("tcp", "localhost:8030")
	// for {
	// 	fmt.Printf("Enter Text: ")
	// 	msg, _ := input.ReadString('\n')
	// 	fmt.Fprintln(conn, msg)
	// 	read(conn)
	// }
	fmt.Println("Client is running")
	go read(&conn)
	write(&conn)
}
