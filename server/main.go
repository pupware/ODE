package main

import (
	"os"
)

var ip = "127.0.0.1"
var port = "6688"

func main() {
	args := os.Args[1:]

	for i := 0; i < len(args)-1; i++ {
		switch args[i] {
		case "--ip":
			ip = args[i+1]
		case "--port":
			port = args[i+1]
		default:
			continue
		}
	}

	create(ip, port)
}
