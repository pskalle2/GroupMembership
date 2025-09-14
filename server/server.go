package main //tells compiler that this is an executable package

import (
	"fmt"                 //string formatting and printing
	"log"                 //logging
	"net"                 //for TCP connections
	"net/rpc"             //RPC package
	"os/exec"             //to execute shell commands
	"path/filepath"       //work with file paths
	"strings"             //string manipulation
)

// GrepReq defines the structure for a grep request. Allows client to send any option of grep arguments.
type GrepReq struct {
	SearchPattern []string
}

// GrepResp defines the structure for a grep response.
type GrepResp struct {
	Result string
}

// GrepRPCService defines a struct that the methods of the net/rpc package can be associated with.
type GrepRPCService struct{}

/* func (g *GrepRPCService) Grep(...): This function will take in data from the client and fill the
GrepReq struct with this data. Then, the function will fill the GrepResp struct with the output of
the grep command, and will use net/rpc to send the response back to the client.
*/
func (g *GrepRPCService) Grep(req *GrepReq, res *GrepResp) error {
	logFiles, err := filepath.Glob("*.log") //Finds all log files in the current directory.

	//Stops execution of this function if there is an error with finding log files.
	if err != nil {
		res.Result = fmt.Sprintf("Error finding log files: %v", err)
		return err
	}

	//Stops execution of this function if no log files can be found.
	if len(logFiles) == 0 {
		res.Result = "No log files matching '*.log' found."
		return nil
	}

	/* Iterates over each log file and executes the grep command with the provided search pattern from
	the client. Accumulates the output for each log file, and stores in the results slice.
	*/
	var results []string
	for _, logFile := range logFiles { 
		args := append(req.SearchPattern, logFile) 
		cmd := exec.Command("grep", args...)
		output, err := cmd.CombinedOutput()

		/* If grep returns exit code 1, it means no matches were found. We can ignore this error and move on.
		For other errors, we log them in the results slice and move on.
		*/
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

		// If there is output, it is formatted with the filename and appended to the results slice.
		if len(output) > 0 {
			results = append(results, fmt.Sprintf("--- %s ---\n%s", logFile, string(output)))
		}
	}

	/* Joins all results into a single string separated by newlines and populates the response struct. If no results, 
	sends a message indicating no matches found. nil is returned to indicate successful completion of the RPC call.
	*/
	if len(results) > 0 {
		res.Result = strings.Join(results, "\n")
	} else {
		res.Result = "Grep ran successfully but found no matches."
	}
	return nil
}

/* func main(): This function sets up the RPC server, registers the GrepRPCService with the RPC server, and starts 
listening for incoming connections on port 43000.
*/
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
	defer listen_.Close() //Ensures the listener is closed when main terminates.
	log.Println("Server is listening on port 43000...")
	serve_.Accept(listen_) //Starts infinite loop to wait for incoming connections and serves requests.
}