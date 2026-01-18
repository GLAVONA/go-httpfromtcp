package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

const address string = "localhost:42069"

func main() {
	addr, err := net.ResolveUDPAddr("udp", address)

	if err != nil {
		log.Fatal("error", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)

	if err != nil {
		log.Fatal("error", err)
	}

	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		line, _, err := reader.ReadLine()

		line = append(line, '\n')
		if err != nil {
			log.Println("error", err)
		}

		_, err = conn.Write(line)

		if err != nil {
			log.Println("error", err)
		}

	}

}
