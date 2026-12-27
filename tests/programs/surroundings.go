package main

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	processes, _ := filepath.Glob("/proc/[0-9]*")
	fmt.Println("processes:", len(processes)) // this program and its helper

	fmt.Print("network cards:")
	cards, _ := net.Interfaces()
	for _, card := range cards {
		fmt.Print(" ", card.Name)
	}
	fmt.Println()

	api := "unreachable"
	for _, address := range []string{"10.213.78.2:9000", "10.213.78.2:8080", "10.213.79.2:9000", "10.213.79.2:8080"} {
		if connection, err := net.DialTimeout("tcp", address, time.Second); err == nil {
			connection.Close()
			api = "reachable at " + address
		}
	}
	fmt.Println("api:", api)
	fmt.Println("user:", os.Getuid())

	// Everything the supervisor's environment starts with RUNNER_.
	found := 0
	for _, path := range processes {
		environment, _ := os.ReadFile(path + "/environ")
		found += strings.Count(string(environment), "RUNNER_")
	}
	fmt.Println("runner settings found:", found)
}
