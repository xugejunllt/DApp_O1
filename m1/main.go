package main
import (
        "fmt"
        "log"
        "math"
        "math/big"
        "github.com/ethereum/go-ethereum/accounts/abi/bind"
        "github.com/ethereum/go-ethereum/common"
        "github.com/ethereum/go-ethereum/ethclient"
        token "basic/erc20" // for demo
)
func main() {
        // 尝试使用另一个公共Sepolia节点，并添加详细错误处理
        // nodeURL := "https://ethereum-sepolia-rpc.publicnode.com"
        // fmt.Printf("正在连接到节点: %s\n", nodeURL)
        // client, err := ethclient.Dial(nodeURL)
        // if err != nil {
        //         fmt.Printf("连接失败，错误类型: %T\n", err)
        //         fmt.Printf("详细错误信息: %v\n", err)
        //         log.Fatal("无法连接到以太坊节点，请检查网络连接和节点URL")
        // }
        // fmt.Println("节点连接成功！")
	client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/qb1nMVhKSXEoHMlEWa75G")
        if err != nil {
                log.Fatal(err)
        }
        // Golem (GNT) Address
	//智能合约地址
        tokenAddress := common.HexToAddress("0xe9E8CD8019a73A0B7B6b86928BDE6bA200bcE7Ea")
        instance, err := token.NewErc20(tokenAddress, client)
        if err != nil {
                log.Fatal(err)
        }
		//账户地址
        address := common.HexToAddress("0x809e8038056eA57771b11E3826674B42Ace0F5CC")
        bal, err := instance.BalanceOf(&bind.CallOpts{}, address)
        if err != nil {
                log.Fatal(err)
        }
        name, err := instance.Name(&bind.CallOpts{})
        if err != nil {
                log.Fatal(err)
        }
        symbol, err := instance.Symbol(&bind.CallOpts{})
        if err != nil {
                log.Fatal(err)
        }
        decimals, err := instance.Decimals(&bind.CallOpts{})
        if err != nil {
                log.Fatal(err)
        }
        fmt.Printf("name: %s\n", name)         // "name: Golem Network"
        fmt.Printf("symbol: %s\n", symbol)     // "symbol: GNT"
        fmt.Printf("decimals: %v\n", decimals) // "decimals: 18"
        fmt.Printf("wei: %s\n", bal) // "wei: 74605500647408739782407023"
        fbal := new(big.Float)
        fbal.SetString(bal.String())
        value := new(big.Float).Quo(fbal, big.NewFloat(math.Pow10(int(decimals))))
        fmt.Printf("balance: %f", value) // "balance: 74605500.647409"
}