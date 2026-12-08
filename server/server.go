package main

import (
	"fmt"
	"net"
)

func handle(client net.Conn) {
	defer client.Close()

	fmt.Printf("Got connection from %s\n", client.RemoteAddr())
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
