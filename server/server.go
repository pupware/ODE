package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func handle(client net.Conn) {
	defer client.Close()

	fmt.Printf("Connection with %s started\n", client.RemoteAddr())
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println(err)
			}
			return
		}

		msg := scanner.Text()
		if err := write(client, []byte(msg)); err != nil {
			return
		}

		switch msg {
		case "exit":
			fmt.Printf("Connection with %s closed\n", client.RemoteAddr())
			return
		}
	}
}

func create(ip string, port string) {
	server, err := net.Listen("tcp", net.JoinHostPort(ip, port))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer server.Close()

	fmt.Printf("Listening on %s\n", net.JoinHostPort(ip, port))

	for {
		client, err := server.Accept()
		if err != nil {
			continue
		}

		handle(client)
	}
}
