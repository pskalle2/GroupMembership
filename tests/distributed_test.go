package tests

import (
	"fmt"
    "os"
	"os/exec"
    "path/filepath"
	"strings"
	"sync"
	"testing"
)

// The server addresses are hardcoded to match the client.
var serverAddresses = []string{
	"fa25-cs425-7801.cs.illinois.edu",
	"fa25-cs425-7802.cs.illinois.edu",
	"fa25-cs425-7803.cs.illinois.edu",
	"fa25-cs425-7804.cs.illinois.edu",
	"fa25-cs425-7805.cs.illinois.edu",
	"fa25-cs425-7806.cs.illinois.edu",
	"fa25-cs425-7807.cs.illinois.edu",
	"fa25-cs425-7808.cs.illinois.edu",
	"fa25-cs425-7809.cs.illinois.edu",
	"fa25-cs425-7810.cs.illinois.edu",
}

// A map to hold the log content for each server.
var logFileContents = make(map[string]string)

// TestDistributedGrep is the main test function.
func TestDistributedGrep(t *testing.T) {
	// Step 1: Generate and distribute log files to all servers.
	setupLogFiles(t)

	// Step 2: Define the test cases.
	testCases := []struct {
		name          string
		pattern       string
		expectedCount int // Number of servers expected to have a match.
	}{
		{"Rare pattern", "RARE_PATTERN_IN_LOG_5", 1},
		{"Frequent pattern", "COMMON_PATTERN_IN_ALL_LOGS", 10},
		{"Somewhat frequent pattern", "SOMEWHAT_FREQUENT_PATTERN", 5},
		{"Pattern in one log", "UNIQUE_TO_LOG_1", 1},
		{"Pattern in some logs", "PATTERN_IN_FIRST_THREE", 3},
		{"Pattern in all logs", "THIS_IS_IN_EVERY_LOG", 10},
		{"Pattern not found", "THIS_PATTERN_DOES_NOT_EXIST", 0},
	}

	// Step 3: Run the test cases.
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Path to the client executable.
			clientPath := "../client/client.go"
			cmd := exec.Command("go", "run", clientPath, "10", tc.pattern)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Failed to execute client: %v\nOutput:\n%s", err, string(output))
			}

			// Verify the output.
			matches := 0
			for block := range strings.SplitSeq(string(output), "--- Results from") {
				if strings.Contains(block, tc.pattern) {
					matches++
				}
			}
			if matches != tc.expectedCount {
				t.Errorf("Expected pattern '%s' to be found on %d servers, but found on %d", tc.pattern, tc.expectedCount, matches)
			}
		})
	}
}

// setupLogFiles generates log content and distributes it to the servers.
func setupLogFiles(t *testing.T) {
	// Get the path to the user's private SSH key.
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("Failed to get user home directory: %v", err)
	}
	keyPath := filepath.Join(homeDir, ".ssh", "id_ed25519")

	// Define the remote username
	remoteUser := "pskalle2"

	var wg sync.WaitGroup
	for i, addr := range serverAddresses {
		// Generate the log content.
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
		for j := 0; j < 10; j++ {
			contentBuilder.WriteString(fmt.Sprintf("Random line %d on server %d\n", j, i+1))
		}
		logFileContents[addr] = contentBuilder.String()

		// Distribute the log file to the server.
		wg.Add(1)
		go func(address, content string) {
			defer wg.Done()

			// Construct the full user@host address
			fullAddress := fmt.Sprintf("%s@%s", remoteUser, address)

			// Derive an id from the hostname suffix (e.g. fa25-cs425-7801... -> "7801")
			id := address
			if idx := strings.LastIndex(address, "-"); idx != -1 {
				part := address[idx+1:]
				if dot := strings.Index(part, "."); dot != -1 {
					part = part[:dot]
				}
				// use last two digits (e.g., "7801" -> "01", "7810" -> "10")
				if len(part) >= 2 {
					id = part[len(part)-2:]
				} else {
					id = "0" + part
				}
			}

			remotePath := fmt.Sprintf("mp1/server/test_vm%s.log", id)
			// Create dirs if needed and write the file using a heredoc to preserve newlines safely.
			remoteCmd := fmt.Sprintf("mkdir -p mp1/server && cat > %s <<'EOF'\n%s\nEOF", remotePath, content)

			cmd := exec.Command("ssh",
				"-i", keyPath,
				"-o", "StrictHostKeyChecking=no",
				"-o", "UserKnownHostsFile=/dev/null",
				fullAddress,
				remoteCmd,
			)

			// Capture stderr for better debugging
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