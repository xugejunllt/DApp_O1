package main

import (
   "context"
    "crypto/ecdsa"
    "fmt"
    "log"
    "math/big"

    // "github.com/ethereum/go-ethereum/accounts/abi/bind"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/core/types"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/ethclient"
)

func main() {

    // 2. 构建连接URL
    infuraURL := "https://eth-sepolia.g.alchemy.com/v2/qb1nMVhKSXEoHMlEWa75G"

    // 3. 创建客户端连接
    client, err := ethclient.Dial(infuraURL)
    if err != nil {
        log.Fatalf("连接至Sepolia网络失败: %v", err)
    }
    defer client.Close()

    // 4. 查询最新的区块号
    header, err := client.HeaderByNumber(context.Background(), nil)
    if err != nil {
        log.Fatalf("获取最新区块头失败: %v", err)
    }
    fmt.Printf("最新区块号: %s\n", header.Number.String())

    // 5. 获取一个特定区块的详细信息 (例如比最新区块早1000个块的区块)
    blockNumber := new(big.Int).Sub(header.Number, big.NewInt(1000))
    block, err := client.BlockByNumber(context.Background(), blockNumber)
    if err != nil {
        log.Fatalf("获取区块信息失败: %v", err)
    }

    // 6. 打印区块信息
    fmt.Printf("区块哈希: %s\n", block.Hash().Hex())
    fmt.Printf("区块时间戳: %d\n", block.Time())
    fmt.Printf("交易数量: %d\n", len(block.Transactions()))

	//==========================================================================
	// 2. 加载发送者私钥 (从环境变量获取，切勿硬编码)
    privateKey, err := crypto.HexToECDSA("3aaeb8bab0a2bc06e54ad1e79bd15762c75e703ae418255b7b32a2b37a499161")
    if err != nil {
        log.Fatal(err)
    }

    // 3. 获取发送者地址
    publicKey := privateKey.Public()
    publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
    if !ok {
        log.Fatal("无法获取公钥")
    }
    fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

    // 4. 设置接收方地址 (请替换为实际地址)
    toAddress := common.HexToAddress("0x67281aE1784c52092C24e92c0Cb21FE2FD723dEC")

    // 5. 获取Nonce、Gas Price、ChainID等交易参数
    nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
    if err != nil {
        log.Fatal(err)
    }
    gasPrice, err := client.SuggestGasPrice(context.Background())
    if err != nil {
        log.Fatal(err)
    }
    chainID, err := client.NetworkID(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    // 6. 定义转账金额 (此处示例为 0.001 ETH)
    value := big.NewInt(1000000000000000) // 1 ETH = 10^18 Wei

    // 7. 估算Gas Limit
    gasLimit := uint64(21000) // 标准转账的Gas Limit

    // 8. 创建交易对象
    tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)

    // 9. 签名交易
    signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
    if err != nil {
        log.Fatal(err)
    }

    // 10. 发送交易
    err = client.SendTransaction(context.Background(), signedTx)
    if err != nil {
        log.Fatal(err)
    }

    // 11. 输出交易哈希
    fmt.Printf("交易已发送，哈希: %s\n", signedTx.Hash().Hex())
}
