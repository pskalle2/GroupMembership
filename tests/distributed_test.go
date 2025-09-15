package tests

import (
	"bufio" 
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

var numVMs = flag.Int("numVMs", 10, "number of VMs to test")
var remoteUser = flag.String("remoteUser", "", "remote SSH username (required)")

var serverAddresses []string

func TestMain(m *testing.M) {
	flag.Parse()

	// Validate command flags
	if *remoteUser == "" {
		fmt.Fprintln(os.Stderr, "Error: -remoteUser flag is required. Specify your remote SSH username (your netid).")
		os.Exit(2)
	}

	// Ensure at least 5 VMs are used
	if *numVMs < 5 {
		fmt.Fprintln(os.Stderr, "Error: -numVMs flag must be at least 5.")
		os.Exit(2)
	}

	// Initialize server addresses based on numVMs
	serverAddresses = make([]string, *numVMs)
	for i := 0; i < *numVMs; i++ {
		vmNum := strconv.Itoa(i + 1)
		if i+1 < 10 {
			vmNum = "0" + vmNum
		}
		serverAddresses[i] = "fa25-cs425-78" + vmNum + ".cs.illinois.edu"
	}
	os.Exit(m.Run())
}

// A map to hold the log content for each server.
var logFileContents = make(map[string]string)

/* getExpectedServers returns a set of hostnames that should contain the given pattern.
This is the source of truth for our tests.
*/
func getExpectedServers(pattern string) map[string]bool {
	expected := make(map[string]bool)
	switch pattern {
	case "RARE_PATTERN_IN_LOG_5":
		expected[serverAddresses[4]] = true // Corresponds to vm-05
	case "COMMON_PATTERN_IN_ALL_LOGS", "THIS_IS_IN_EVERY_LOG":
		for _, addr := range serverAddresses {
			expected[addr] = true
		}
	case "SOMEWHAT_FREQUENT_PATTERN":
		for i := 0; i < 5; i++ {
			expected[serverAddresses[i]] = true // First 5 servers
		}
	case "UNIQUE_TO_LOG_1":
		expected[serverAddresses[0]] = true // Corresponds to the first vm
	case "PATTERN_IN_FIRST_THREE":
		for i := 0; i < 3; i++ {
			expected[serverAddresses[i]] = true // First 3 servers
		}
	case "THIS_PATTERN_DOES_NOT_EXIST":
		// No servers are expected to have this pattern.
	}
	return expected
}

// TestDistributedGrep is the main test function.
func TestDistributedGrep(t *testing.T) {
	setupLogFiles(t)

	// Test Cases Definition
	testCases := []struct {
		name    string
		pattern string
	}{
		{"Rare pattern", "RARE_PATTERN_IN_LOG_5"},
		{"Frequent pattern", "COMMON_PATTERN_IN_ALL_LOGS"},
		{"Somewhat frequent pattern", "SOMEWHAT_FREQUENT_PATTERN"},
		{"Pattern in one log", "UNIQUE_TO_LOG_1"},
		{"Pattern in some logs", "PATTERN_IN_FIRST_THREE"},
		{"Pattern in all logs", "THIS_IS_IN_EVERY_LOG"},
		{"Pattern not found", "THIS_PATTERN_DOES_NOT_EXIST"},
	}

	// This is where tests cases are ran.
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clientPath := "../client/client.go"
			cmd := exec.Command("go", "run", clientPath, strconv.Itoa(*numVMs), tc.pattern)
			cmd.Stdin = strings.NewReader("q\n")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Failed to execute client: %v\nOutput:\n%s", err, string(output))
			}

			expectedServers := getExpectedServers(tc.pattern)
			actualServers := make(map[string]bool)

			scanner := bufio.NewScanner(strings.NewReader(string(output)))
			for scanner.Scan() {
				line := scanner.Text()
				parts := strings.Split(line, ":")
				if len(parts) < 3 {
					continue // Not a valid result line.
				}

				hostname := parts[0]
				countPart := strings.TrimSpace(parts[2])
				countFields := strings.Fields(countPart)
				if len(countFields) < 1 {
					continue
				}

				count, err := strconv.Atoi(countFields[0])
				if err != nil {
					continue // Could not parse the number.
				}

				// A count > 0 indicates the pattern was found on that server.
				if count > 0 {
					actualServers[hostname] = true
				}
			}

			// Compare the set of expected servers with the actual servers.
			var missingServers []string
			for server := range expectedServers {
				if !actualServers[server] {
					missingServers = append(missingServers, server)
				}
			}
			

			var unexpectedServers []string
			for server := range actualServers {
				if !expectedServers[server] {
					unexpectedServers = append(unexpectedServers, server)
				}
			}

			// Report a detailed error if there's any discrepancy.
			if len(missingServers) > 0 || len(unexpectedServers) > 0 {
				var errorMsg strings.Builder
				errorMsg.WriteString(fmt.Sprintf("Mismatch for pattern '%s':\n", tc.pattern))
				if len(missingServers) > 0 {
					errorMsg.WriteString(fmt.Sprintf("    - Expected pattern BUT DID NOT FIND on: %s\n", strings.Join(missingServers, ", ")))
				}
				if len(unexpectedServers) > 0 {
					errorMsg.WriteString(fmt.Sprintf("    - Found pattern UNEXPECTEDLY on: %s\n", strings.Join(unexpectedServers, ", ")))
				}
				t.Error(errorMsg.String())
			}
		})
	}
}

// setupLogFiles generates log content and distributes it to the servers.
func setupLogFiles(t *testing.T) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("Failed to get user home directory: %v", err)
	}
	keyPath := filepath.Join(homeDir, ".ssh", "id_ed25519")

	var wg sync.WaitGroup
	for i, addr := range serverAddresses {
		
		// Generate the log files.
		var contentBuilder strings.Builder
		contentBuilder.WriteString("THIS_IS_IN_EVERY_LOG\n")
		contentBuilder.WriteString("COMMON_PATTERN_IN_ALL_LOGS\n")
		if i < 5 {
			contentBuilder.WriteString("SOMEWHAT_FREQUENT_PATTERN\n")
		}
		if i < 3 {
			contentBuilder.WriteString("PATTERN_IN_FIRST_THREE\n")
		}
		if i == 0 {
			contentBuilder.WriteString("UNIQUE_TO_LOG_1\n")
		}
		if i == 4 {
			contentBuilder.WriteString("RARE_PATTERN_IN_LOG_5\n")
		}
		// Add some random lines.
		for j := 0; j < *numVMs; j++ {
			contentBuilder.WriteString(fmt.Sprintf("Random line %d on server %d\n", j, i+1))
		}
		logFileContents[addr] = contentBuilder.String()

		// Distribute the log file to the server.
		wg.Add(1)
		go func(address, content string) {
			defer wg.Done()

			fullAddress := fmt.Sprintf("%s@%s", *remoteUser, address)
			id := address
			if idx := strings.LastIndex(address, "-"); idx != -1 {
				part := address[idx+1:]
				if dot := strings.Index(part, "."); dot != -1 {
					part = part[:dot]
				}
				if len(part) >= 2 {
					id = part[len(part)-2:]
				} else {
					id = "0" + part
				}
			}

			remotePath := fmt.Sprintf("mp1/server/test_vm%s.log", id)
			remoteCmd := fmt.Sprintf("mkdir -p mp1/server && cat > %s <<'EOF'\n%s\nEOF", remotePath, content)

			cmd := exec.Command("ssh",
				"-i", keyPath,
				"-o", "StrictHostKeyChecking=no",
				"-o", "UserKnownHostsFile=/dev/null",
				fullAddress,
				remoteCmd,
			)

			var stderr strings.Builder
			cmd.Stderr = &stderr
			err := cmd.Run()
			if err != nil {
				t.Logf("Failed to create log file on %s: %v. Stderr: %s", address, err, stderr.String())
			}
		}(addr, logFileContents[addr])
	}
	wg.Wait()
}