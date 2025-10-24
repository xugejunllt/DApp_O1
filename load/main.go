package main

import (
	"log"

	store "basic/store"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
    contractAddr = "0x861e397E8A818A7D0270deA39EA27c6eBF918526"
)

func main() {
    // client, err := ethclient.Dial("http://127.0.0.1:7545") //127.0.0.1:56278
    client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/qb1nMVhKSXEoHMlEWa75G") //127.0.0.1:56278
    if err != nil {
        log.Fatal(err)
    }
    storeContract, err := store.NewStore(common.HexToAddress(contractAddr), client)
    if err != nil {
        log.Fatal(err)
    }

    _ = storeContract
}