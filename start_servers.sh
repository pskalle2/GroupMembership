#!/bin/bash

# Server addresses from your test file
SERVERS=(
    "fa25-cs425-7801.cs.illinois.edu"
    "fa25-cs425-7802.cs.illinois.edu"
    "fa25-cs425-7803.cs.illinois.edu"
    "fa25-cs425-7804.cs.illinois.edu"
    "fa25-cs425-7805.cs.illinois.edu"
    "fa25-cs425-7806.cs.illinois.edu"
    "fa25-cs425-7807.cs.illinois.edu"
    "fa25-cs425-7808.cs.illinois.edu"
    "fa25-cs425-7809.cs.illinois.edu"
    "fa25-cs425-7810.cs.illinois.edu"
)

# Your remote username (replace with your own if different)
# The test file uses "pskalle2"
REMOTE_USER="pskalle2"

# Path to the server code on your local machine
LOCAL_SERVER_PATH="./server"

for SERVER in "${SERVERS[@]}"
do
    echo "Deploying and starting server on $SERVER..."
    FULL_ADDRESS="$REMOTE_USER@$SERVER"

    # Copy the server directory to the remote machine
    scp -r "$LOCAL_SERVER_PATH" "$FULL_ADDRESS:~/"

    # SSH into the remote machine and run the server in the background
    ssh "$FULL_ADDRESS" "cd ~/server && go run server.go > server.log 2>&1 &"

    echo "Server started on $SERVER"
done

echo "All servers have been started."