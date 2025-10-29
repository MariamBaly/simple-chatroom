package main

import (
	"bufio"
	"fmt"
	"net/rpc"
	"os"
	"strings"
)

func main() {
	client, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		fmt.Println("❌ Error connecting to server:", err)
		return
	}
	defer client.Close()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	for {
		fmt.Print("You: ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "exit" {
			fmt.Println("👋 Exiting chat...")
			break
		}

		msg := MessageArg{From: name, Content: text}
		var reply Reply

		err = client.Call("ChatServer.SendMessage", msg, &reply)
		if err != nil {
			fmt.Println("❌ RPC Error:", err)
			break
		}

		fmt.Println("\n💬 Chat History:")
		for _, m := range reply.History {
			fmt.Printf("%s: %s\n", m.From, m.Content)
		}
		fmt.Println()
	}
}
