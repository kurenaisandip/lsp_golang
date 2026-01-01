package main

import (
	"bufio"
	"fmt"
	"log"
	myrpc "lsp_golang/rpc"
	"os"
)

func main() {
	logger := getLogger("/Users/sandiprai/Documents/Coding Project /go/lsp_golang/lsp.txt")
	logger.Println("LSP Server started")
	fmt.Println("Hi everything is ok")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(myrpc.Split)
	for scanner.Scan() {
		msg := scanner.Text()
		handleMessage(msg)
	}

}

func handleMessage(_ any) {

}

func getLogger(filename string) *log.Logger {
	logfile, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		panic("hey, u didn't get the file.")
	}

	return log.New(logfile, "log: ", log.Ldate|log.Ltime|log.Lshortfile)
}
