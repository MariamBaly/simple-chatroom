# 🗨️ Simple Chatroom – Assignment 04

##  Description
This project is a simple chatroom built using **Go RPC (Remote Procedure Call)**.  
It allows multiple clients to connect to a central server and exchange messages in real-time.

- The **Server** stores all messages in a list.
- The **Client** can send new messages and fetch the full chat history.
- The chat continues until the client types `"exit"`.

---

## 🧠 How It Works
1. Run the **server** first:
   ```bash
   go run server/server.go
   
Chat server running on port 4384...

 ```bash
   go run client/client.go
 ```
Enter your name and start chatting!

 # Demo Video
https://drive.google.com/file/d/1P-THxC-U5HzIQlDw2aGA3p0p62OeMiwp/view?usp=sharing
