package main

type MessageArg struct {
	From    string
	Content string
}

type Reply struct {
	History []MessageArg
}
