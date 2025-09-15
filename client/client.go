package main

import (
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strconv"
	"sync"
	"time"
)

// GrepRequest defines the structure for a grep request.
type GrepReq struct {
	SearchPattern []string
}

// GrepResponse defines the structure for a grep response.
type GrepResp struct {
	Result string
}

// Entry point of the client application. Takes in the number of servers and grep arguments from command line and queries all servers concurrently.
func main() {
	if len(os.Args) < 3 {
		log.Fatalf("Usage: go run client.go <n> <grep_options_and_pattern>")
	}
	n, err := strconv.Atoi(os.Args[1])
	grepArgs := os.Args[2:]

	// Validating command line arguments
	if err != nil {
		log.Fatalf("Invalid number provided for n: %v", err)
	}
	if n <= 5 {
		log.Fatalf("n must be greater than 5")
	}

	const serverPort = "43000"

	var serverAddresses = make([]string, n)
	for i := range serverAddresses {
		vmNum := strconv.Itoa(i + 1)
		if i+1 < 10 {
			vmNum = "0" + vmNum
		}
		serverAddresses[i] = "fa25-cs425-78" + vmNum + ".cs.illinois.edu:" + serverPort
	}

	var wg sync.WaitGroup
	request := &GrepReq{SearchPattern: grepArgs}
	clock_start := time.Now()

	// Iterate over all server addresses and query them concurrently.
	for _, addr := range serverAddresses {
		wg.Add(1)
		go func(address string) {
			defer wg.Done()
			// Establish a connection to the RPC server.
			client, err := rpc.Dial("tcp", address)
			if err != nil {
				log.Printf("Failed to connect to %s: %v", address, err)
				return
			}
			defer client.Close()

			var response GrepResp
			// Call the remote Grep method.
			err = client.Call("GrepRPCService.Grep", request, &response)
			if err != nil {
				log.Printf("Error calling RPC on %s: %v", address, err)
				return
			}

			if response.Result != "" {
				fmt.Printf("--- Results from %s ---\n%s\n", address, response.Result)
			}
		}(addr)
	}

	// Wait for all goroutines to finish.
	wg.Wait()
	clock_end := time.Now()
	fmt.Printf("Total time taken: %v\n", clock_end.Sub(clock_start))
}
