package main

import (
	"fmt"
	"net"
	"os"
)

//define server consts

const (
	SERVER_HOST = "localhost"
	SERVER_PORT = "9900"
	SERVER_TYPE = "tcp"
)

func main() {
	fmt.Println("Connection to the server")

	server, err := net.Listen(SERVER_TYPE, SERVER_HOST+":"+SERVER_PORT)

	if err != nil {
		fmt.Println("Error listening to server", err.Error())
		os.Exit(1)
	}
	defer server.Close()

	fmt.Println("Listening to Server at ", SERVER_HOST+":"+SERVER_PORT)
	fmt.Println("Waiting for clients")

	for {
		connection, err := server.Accept()
		if err != nil {
			fmt.Println("Error accepting", err.Error())
			os.Exit(1)
		}
		fmt.Println("Client Connected")
		go processClient(connection)

	}

}

func processClient(connection net.Conn) {
	readBuffer := make([]byte, 1024)
	messageLength, err := connection.Read(readBuffer)
	if err != nil {
		fmt.Println("Error reading from the buffer ", err.Error())
	}
	fmt.Println("Messsage Received", string(readBuffer[:messageLength]))
	_, writeErr := connection.Write([]byte("Got your message:" + string(readBuffer[:messageLength])))
	if writeErr != nil {
		fmt.Println("Error sending", writeErr.Error())
	}
	connection.Close()
}
