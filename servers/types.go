package main

type MessageArg struct {
	From    string
	Content string
}

type ChatServer struct {
	Messages []MessageArg
}

type Reply struct {
	History []MessageArg
}
