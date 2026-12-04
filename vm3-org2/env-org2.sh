export FABRIC_CFG_PATH=/root/fabric/config
export CORE_PEER_TLS_ENABLED=true
export CORE_PEER_LOCALMSPID=Org2MSP
export CORE_PEER_ADDRESS=peer0.org2.example.com:7051
export CORE_PEER_TLS_ROOTCERT_FILE=/root/blockchain/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt
export CORE_PEER_MSPCONFIGPATH=/root/blockchain/organizations/peerOrganizations/org2.example.com/users/Admin@org2.example.com/msp
export ORDERER_CA=/root/blockchain/orderer-tls/ca.crt
export ORG2_TLS=/root/blockchain/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt
export ORG1_TLS=/root/blockchain/peer-tls/org1-ca.crt
export ORG3_TLS=/root/blockchain/peer-tls/org3-ca.crt

