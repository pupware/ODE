package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func help() {
	fmt.Printf("help    Show available commands\n")
	fmt.Printf("info    Show connection information\n")
	fmt.Printf("clear   Clear screen\n")
	fmt.Printf("exit    Exit both client and server\n")
}

func clear() {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", "cls")
	} else {
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Println(err)
	}
}
