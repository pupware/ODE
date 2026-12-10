package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func handle(client net.Conn) {
	defer client.Close()
	defer fmt.Printf("Connection with %s closed\n", client.RemoteAddr())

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
		switch msg {
		case "help":
			help()
			continue
		case "clear":
			clear()
			continue
		}

		if err := write(client, []byte(msg)); err != nil {
			return
		}

		if msg == "exit" {
			return
		}

		res, err := read(client)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Printf("%s", string(res))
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

	client, err := server.Accept()
	if err != nil {
		fmt.Println(err)
	}

	handle(client)
}
