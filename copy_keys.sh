grp="78"
netid="pskalle2"
for i in {1..10}
do
    echo "*******************************************************************************************"
    echo "***********************************Setting up server $i ***********************************"
    vmnum=$(printf "%02d" $i)
    ssh-copy-id -i ~/.ssh/id_ed25519.pub $netid@fa25-cs425-${grp}${vmnum}.cs.illinois.edu
done