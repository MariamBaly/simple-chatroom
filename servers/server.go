package main

import (
	"fmt"
	"net"
	"net/rpc"
)

func (s *ChatServer) SendMessage(msg MessageArg, reply *Reply) error {
	s.Messages = append(s.Messages, msg)
	reply.History = s.Messages
	return nil
}

func main() {
	server := new(ChatServer)
	rpc.Register(server)

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("🚀 Chat server running on port 1234...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
