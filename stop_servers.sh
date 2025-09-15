#!/bin/bash

if [ $# -lt 1 ]; then
    echo "Usage: $0 <remote_username>"
    echo "Enter your netid"
    exit 1
fi

REMOTE_USER="$1"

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

for SERVER in "${SERVERS[@]}"
do
    echo "Stopping server on $SERVER..."
    FULL_ADDRESS="$REMOTE_USER@$SERVER"

    # Find and kill the specific server process.
    # The brackets around the 's' in 'server' prevent the pkill command from finding itself.
    ssh "$FULL_ADDRESS" "pkill -u $REMOTE_USER -f server"

    echo "Server stopped on $SERVER"
done

echo "All servers have been stopped."
