#!/bin/bash

grp="78"
netid="pskalle2"
repo_url="https://gitlab.engr.illinois.edu/vmadhan2/mp1.git"
target_dir="CS425_repo"

for i in {1..10}
do
    vmnum=$(printf "%02d" $i)
    vmhost="${netid}@fa25-cs425-${grp}${vmnum}.cs.illinois.edu"
    echo "Cloning repo on $vmhost..."
    ssh "$vmhost" "git clone $repo_url $target_dir"
done