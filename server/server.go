package main

import (
	"bufio"
	"fmt"
	"net"
)

type Message struct {
	sender  int
	message string
}

func handleError(err error) {
	// TODO: all
	// Deal with an error event.
	if err != nil {
		fmt.Println("error:", err)
	}
}

func acceptConns(ln net.Listener, conns chan net.Conn) {
	// TODO: all
	// Continuously accept a network connection from the Listener
	// and add it to the channel for handling connections.
	for {
		conn, connErr := ln.Accept()
		if connErr == nil {
			conns <- conn
			fmt.Println("Accepted a connection")
		} else {
			fmt.Println("ConnErr: ", connErr)
		}

	}

}

func handleClient(client net.Conn, clientid int, msgs chan Message) {
	// TODO: all
	// So long as this connection is alive:
	// Read in new messages as delimited by '\n's
	// Tidy up each message and add it to the messages channel,
	// recording which client it came from.

	fmt.Println("Handling client at 3")
	reader := bufio.NewReader(client)
	for {
		msg, msgErr := reader.ReadString('\n')
		if msgErr == nil {
			fmt.Println(msg)
			message := Message{sender: clientid, message: msg}
			msgs <- message
		} else {
			break
			fmt.Println("MsgErr: ", msgErr)
		}
	}
}

func handleMessages(clients map[int]net.Conn, msg Message) {
	fmt.Println("In messages")
	senderId := msg.sender
	message := msg.message
	for client, conn := range clients {
		if client != senderId {
			fmt.Fprintln(conn, message)
		}
	}
}

// func handleConnection(conn net.Conn) {
// 	for {
// 		reader := bufio.NewReader(conn)
// 		msg, _ := reader.ReadString('\n')
// 		fmt.Println(msg)
// 		fmt.Fprintln(conn, "OK")
// 	}
// }

func main() {
	// Read in the network port we should listen on, from the commandline argument.
	// ln, _ := net.Listen("tcp", "localhost:8030")
	// for {
	// 	conn, _ := ln.Accept()
	// 	go handleConnection(conn)
	// }

	// Default to port 8030
	// portPtr := flag.String("port", ":8030", "port to listen on")
	// flag.Parse()

	//TODO Create a Listener for TCP connections on the port given above.
	ln, _ := net.Listen("tcp", "localhost:8030")
	fmt.Println("Server is listening...")
	//Create a channel for connections
	conns := make(chan net.Conn)
	//Create a channel for messages
	msgs := make(chan Message)
	//Create a mapping of IDs to connections
	clients := make(map[int]net.Conn)

	//Start accepting connections
	go acceptConns(ln, conns)
	for {
		select {
		case conn := <-conns:
			//TODO Deal with a new connection
			// - assign a client ID
			// - add the client to the clients map
			// - start to asynchronously handle messages from this client
			id := len(clients) + 1
			clients[id] = conn
			go handleClient(conn, id, msgs)

		case msg := <-msgs:
			//TODO Deal with a new message
			// Send the message to all clients that aren't the sender
			// go handleMessages(clients, msg)
			senderId := msg.sender
			message := msg.message
			for client, conn := range clients {
				if client != senderId {
					fmt.Fprintln(conn, message)
				}
			}
		}
	}
}
