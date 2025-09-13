package main

import (
	"fmt"                 //string manipulation
	"log"                 //logging
	"net"                 //for TCP connections
	"net/rpc"             //RPC package
	"os/exec"             //to execute shell commands
	"path/filepath"
	"strings"
)

// GrepReq defines the structure for a grep request. Allows client to send any option of grep arguments.
type GrepReq struct {
	SearchPattern []string
}

// GrepResp defines the structure for a grep response.
type GrepResp struct {
	Result string
}

// GrepRPCService defines the RPC service that handles grep commands.
type GrepRPCService struct{}

/* func (g *GrepRPCService) Grep(...): This function will take in data from the client and fill the
GrepReq struct with this data. Then, the function will fill the GrepResp struct with the output of
the grep command, and will use net/rpc to send the response back to the client.
*/
func (g *GrepRPCService) Grep(req *GrepReq, res *GrepResp) error {
	logFiles, err := filepath.Glob("*.log")
	if err != nil {
		res.Result = fmt.Sprintf("Error finding log files: %v", err)
		return err
	}
	if len(logFiles) == 0 {
		res.Result = "No log files matching '*.log' found."
		return nil
	}
	var results []string
	for _, logFile := range logFiles {
		args := append(req.SearchPattern, logFile)
		cmd := exec.Command("grep", args...)
		output, err := cmd.CombinedOutput()
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				if exitError.ExitCode() == 1 {
					continue
				}
			} else {
				errorMsg := fmt.Sprintf("Error executing grep on %s: %v\n%s", logFile, err, string(output))
				results = append(results, errorMsg)
			}
			continue
		}
		if len(output) > 0 {
			results = append(results, fmt.Sprintf("--- %s ---\n%s", logFile, string(output)))
		}
	}
	if len(results) > 0 {
		res.Result = strings.Join(results, "\n")
	} else {
		res.Result = "Grep ran successfully but found no matches."
	}
	return nil
}

func main() {
	serve_ := rpc.NewServer()
	serverSetupErr := serve_.Register(&GrepRPCService{})
	if serverSetupErr != nil {
		log.Fatalf("Error registering RPC service: %v", serverSetupErr)
	}
	listen_, listenErr := net.Listen("tcp", ":43000")
	if listenErr != nil {
		log.Fatalf("Error starting listener: %v", listenErr)
	}
	defer listen_.Close()
	log.Println("Server is listening on port 43000...")
	serve_.Accept(listen_)
}