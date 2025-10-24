package main

import (
    "context"
    "fmt"
    "log"
    "math/big"
    "strings"

    "github.com/ethereum/go-ethereum"
    "github.com/ethereum/go-ethereum/accounts/abi"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/ethclient"
)

// StoreABI 是智能合约的ABI定义，用于与合约交互和解析事件[9](@ref)
var StoreABI = `[{"inputs":[{"internalType":"string","name":"_version","type":"string"}],"stateMutability":"nonpayable","type":"constructor"},{"anonymous":false,"inputs":[{"indexed":false,"internalType":"bytes32","name":"key","type":"bytes32"},{"indexed":false,"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"ItemSet","type":"event"},{"inputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"name":"items","outputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"bytes32","name":"key","type":"bytes32"},{"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"setItem","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[],"name":"version","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"}]`

func main() {
    // 连接到以太坊节点（这里使用的是Sepolia测试网）[1](@ref)
    client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/qb1nMVhKSXEoHMlEWa75G")
    if err != nil {
        log.Fatal(err)
    }

    // 设置要监听的合约地址
    contractAddress := common.HexToAddress("0xd3f1448303Cd0366358ac039D31C8AeA4a03005B")
    
    // 创建过滤查询，用于获取特定区块范围和的合约事件日志[6](@ref)
    // 使用Alchemy Free tier建议的精确区块范围
    fromBlock := big.NewInt(9465080) // 0x906cf8 十进制表示
    toBlock := big.NewInt(9465089)   // 0x906d01 十进制表示，正好10个区块范围
    
    query := ethereum.FilterQuery{
        FromBlock: fromBlock,
        ToBlock:   toBlock,
        Addresses: []common.Address{
            contractAddress, // 只监听特定合约地址的事件
        },
        // Topics: [][]common.Hash{
        //  {}, // 可以在此处添加特定主题过滤（已注释）[10](@ref)
        //  {},
        // },
    }

    // 根据查询条件获取事件日志
    logs, err := client.FilterLogs(context.Background(), query)
    if err != nil {
        log.Fatal(err)
    }

    // 从ABI字符串解析合约ABI[9](@ref)
    contractAbi, err := abi.JSON(strings.NewReader(StoreABI))
    if err != nil {
        log.Fatal(err)
    }

    // 遍历所有获取到的事件日志[7](@ref)
    for _, vLog := range logs {
        fmt.Println(vLog.BlockHash.Hex()) // 打印区块哈希
        fmt.Println(vLog.BlockNumber)     // 打印区块号
        fmt.Println(vLog.TxHash.Hex())    // 打印交易哈希
        
        // 定义与ItemSet事件数据结构匹配的匿名结构体
        event := struct {
            Key   [32]byte
            Value [32]byte
        }{}
        
        // 解析日志数据中的非索引参数[8](@ref)
        err := contractAbi.UnpackIntoInterface(&event, "ItemSet", vLog.Data)
        if err != nil {
            log.Fatal(err)
        }

        // 打印解析后的事件参数（十六进制格式）
        fmt.Println(common.Bytes2Hex(event.Key[:]))   // 事件的key参数
        fmt.Println(common.Bytes2Hex(event.Value[:])) // 事件的value参数
        
        // 处理事件的主题（Topics）
        var topics []string
        for i := range vLog.Topics {
            topics = append(topics, vLog.Topics[i].Hex())
        }

        fmt.Println("topics[0]=", topics[0]) // 第一个主题是事件签名的哈希值
        if len(topics) > 1 {
            // 打印索引主题（事件的索引参数）[5](@ref)
            fmt.Println("indexed topics:", topics[1:])
        }
    }

    // 计算ItemSet事件的签名哈希（用于识别特定事件）[4](@ref)
    eventSignature := []byte("ItemSet(bytes32,bytes32)")
    hash := crypto.Keccak256Hash(eventSignature)
    fmt.Println("signature topics=", hash.Hex())
}