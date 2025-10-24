package main

import (
    "context"    // 提供上下文控制，用于超时和取消操作
    "crypto/ecdsa"    // 椭圆曲线数字签名算法，用于加密签名
    "encoding/hex"    // 十六进制编码解码
    "fmt"    // 格式化输入输出
    "log"    // 日志记录
    "math/big"    // 大整数处理，用于以太坊数值计算
    "time"    // 时间操作

    "github.com/ethereum/go-ethereum"    // 以太坊核心包
    "github.com/ethereum/go-ethereum/common"    // 通用类型（地址、哈希等）
    "github.com/ethereum/go-ethereum/core/types"    // 核心类型（交易、区块等）
    "github.com/ethereum/go-ethereum/crypto"    // 加密功能
    "github.com/ethereum/go-ethereum/ethclient"    // 以太坊客户端
)

const (
    // store合约的字节码（编译后的智能合约二进制代码）
    contractBytecode = "608060405234801561000f575f5ffd5b5060405161088738..."  // 完整的合约字节码
)

func main() {
    // 连接到以太坊网络（这里使用 Sepolia 测试网络）
    fmt.Println("正在连接到以太坊Sepolia测试网络...")
    client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/qb1nMVhKSXEoHMlEWa75G")
    if err != nil {
        fmt.Printf("连接错误: %v\n", err)
        log.Fatal(err)  // 如果连接失败，立即终止程序
    }
    fmt.Println("成功连接到以太坊网络")

    // 从十六进制字符串加载私钥（实际应用中应使用环境变量等安全方式）
    privateKey, err := crypto.HexToECDSA("3aaeb8bab0a2bc06e54ad1e79bd15762c75e703ae418255b7b32a2b37a499161")
    if err != nil {
        log.Fatal(err)  // 私钥格式错误时终止程序
    }

    // 从私钥获取对应的公钥
    publicKey := privateKey.Public()
    // 将公钥断言为ECDSA类型（以太坊使用的椭圆曲线算法）
    publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
    if !ok {
        log.Fatal("error casting public key to ECDSA")  // 类型断言失败
    }

    // 从公钥推导出以太坊地址（这是你的账户地址）
    fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

    // 获取该地址的下一个可用nonce值（防止重复交易）
    nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
    if err != nil {
        log.Fatal(err)
    }

    // 获取当前网络建议的gas价格（交易手续费单价）
    gasPrice, err := client.SuggestGasPrice(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    // 解码合约字节码（从十六进制字符串转换为字节数组）
    data, err := hex.DecodeString(contractBytecode)
    if err != nil {
        log.Fatal(err)
    }

    // 创建合约部署交易
    // 参数：nonce(交易序列号), 转账金额(0), gas上限, gas价格, 合约字节码
    tx := types.NewContractCreation(nonce, big.NewInt(0), 3000000, gasPrice, data)

    // 获取网络ID（用于EIP-155重放攻击保护）
    chainID, err := client.NetworkID(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    // 使用私钥对交易进行签名（EIP-155标准）
    signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
    if err != nil {
        log.Fatal(err)
    }

    // 发送已签名的交易到以太坊网络
    err = client.SendTransaction(context.Background(), signedTx)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Transaction sent: %s\n", signedTx.Hash().Hex())

    // 等待交易被挖矿确认
    receipt, err := waitForReceipt(client, signedTx.Hash())
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Contract deployed at: %s\n", receipt.ContractAddress.Hex())
}

// waitForReceipt 函数等待交易被确认并返回交易收据
func waitForReceipt(client *ethclient.Client, txHash common.Hash) (*types.Receipt, error) {
    for {
        // 查询交易收据
        receipt, err := client.TransactionReceipt(context.Background(), txHash)
        if err == nil {
            return receipt, nil  // 交易已确认，返回收据
        }
        if err != ethereum.NotFound {
            return nil, err  // 发生其他错误，返回错误
        }
        // 等待一段时间后再次查询
        time.Sleep(1 * time.Second)
    }
}