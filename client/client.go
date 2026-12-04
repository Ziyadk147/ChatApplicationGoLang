package main

import (
	"fmt"
	"net"
)

const (
	SERVER_HOST = "localhost"
	SERVER_PORT = "9900"
	SERVER_TYPE = "tcp"
)

func main() {
	connection, err := net.Dial(SERVER_TYPE, SERVER_HOST+":"+SERVER_PORT)
	if err != nil {
		fmt.Println("error connecting to the server", err.Error())
		panic(err)
	}

	var userInput string
	userInput = getInput()
	// write to the server
	connection.Write([]byte(userInput))
	// read from the server
	readBuffer := make([]byte, 1024)
	messageLength, err := connection.Read(readBuffer)
	if err != nil {
		panic(err)
	}
	fmt.Println("Fetched from server:", string(readBuffer[:messageLength]))
	defer connection.Close()
}

func getInput() string {
	var input string
	fmt.Println("Enter your Message: ")
	fmt.Scan(&input)
	return input
}
