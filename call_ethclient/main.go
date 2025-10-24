package main

import (
    "context"
    "crypto/ecdsa" // 用于椭圆曲线数字签名算法
    "fmt"
    "log"
    "math/big"
    "strings"
    "time"

    "github.com/ethereum/go-ethereum"
    "github.com/ethereum/go-ethereum/accounts/abi" // 用于处理智能合约ABI
    "github.com/ethereum/go-ethereum/common" // 提供常见类型如Address、Hash
    "github.com/ethereum/go-ethereum/core/types" // 包含核心类型如交易、区块
    "github.com/ethereum/go-ethereum/crypto" // 密码学相关函数
    "github.com/ethereum/go-ethereum/ethclient" // 以太坊客户端
)

const (
    contractAddr = "0x8D4141ec2b522dE5Cf42705C3010541B4B3EC24e" // 目标合约地址
)

func main() {
    // 连接到以太坊节点（此处需要替换为实际的节点URL）
    client, err := ethclient.Dial("<execution-layer-endpoint-url>")
    if err != nil {
        log.Fatal(err)
    }

    // 从十六进制字符串加载私钥（此处需要替换为实际私钥）
    privateKey, err := crypto.HexToECDSA("<your private key>")
    if err != nil {
        log.Fatal(err)
    }

    // 获取公钥地址
    publicKey := privateKey.Public() // 从私钥获取公钥
    publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey) // 类型断言为ECDSA公钥
    if !ok {
        log.Fatal("error casting public key to ECDSA")
    }
    fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA) // 从公钥推导出以太坊地址[4](@ref)

    // 获取 nonce（交易序列号）
    nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
    if err != nil {
        log.Fatal(err)
    }

    // 估算当前网络推荐的燃气价格
    gasPrice, err := client.SuggestGasPrice(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    // 准备交易数据：从JSON字符串解析合约ABI
    contractABI, err := abi.JSON(strings.NewReader(`[{"inputs":[{"internalType":"string","name":"_version","type":"string"}],"stateMutability":"nonpayable","type":"constructor"},{"anonymous":false,"inputs":[{"indexed":false,"internalType":"bytes32","name":"key","type":"bytes32"},{"indexed":false,"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"ItemSet","type":"event"},{"inputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"name":"items","outputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"bytes32","name":"key","type":"bytes32"},{"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"setItem","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[],"name":"version","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"}]`))
    if err != nil {
        log.Fatal(err)
    }

    methodName := "setItem" // 要调用的合约函数名
    var key [32]byte        // 定义32字节数组作为键
    var value [32]byte      // 定义32字节数组作为值

    // 将字符串数据拷贝到字节数组中
    copy(key[:], []byte("demo_save_key_use_abi"))
    copy(value[:], []byte("demo_save_value_use_abi_11111"))
    
    // 使用ABI打包函数调用数据（编码为区块链可识别的格式）
    input, err := contractABI.Pack(methodName, key, value)
    if err != nil {
        log.Fatal(err)
    }

    // 创建交易并签名交易
    chainID := big.NewInt(int64(11155111)) // 设置链ID（此处为Sepolia测试网）
    // 创建新的交易对象[1](@ref)
    tx := types.NewTransaction(nonce, common.HexToAddress(contractAddr), big.NewInt(0), 300000, gasPrice, input)
    // 使用私钥对交易进行签名[1](@ref)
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
    
    // 等待交易被打包进区块并获取收据
    _, err = waitForReceipt(client, signedTx.Hash())
    if err != nil {
        log.Fatal(err)
    }

    // 查询刚刚设置的值（调用合约的只读函数）[6](@ref)
    callInput, err := contractABI.Pack("items", key) // 打包查询请求
    if err != nil {
        log.Fatal(err)
    }
    to := common.HexToAddress(contractAddr)
    // 构造调用消息（不消耗Gas的只读调用）
    callMsg := ethereum.CallMsg{
        To:   &to,
        Data: callInput,
    }

    // 执行合约调用（不会上链，仅查询当前状态）
    result, err := client.CallContract(context.Background(), callMsg, nil)
    if err != nil {
        log.Fatal(err)
    }

    // 解析合约返回的字节数据
    var unpacked [32]byte
    err = contractABI.UnpackIntoInterface(&unpacked, "items", result)
    if err != nil {
        log.Fatal(err)
    }
    // 验证合约中存储的值是否与原始值一致
    fmt.Println("is value saving in contract equals to origin value:", unpacked == value)
}

// waitForReceipt 函数等待交易被确认并返回交易收据[1](@ref)
func waitForReceipt(client *ethclient.Client, txHash common.Hash) (*types.Receipt, error) {
    for {
        // 定期查询交易收据
        receipt, err := client.TransactionReceipt(context.Background(), txHash)
        if err == nil {
            return receipt, nil // 成功获取收据，表示交易已被确认
        }
        if err != ethereum.NotFound {
            return nil, err // 出现其他错误
        }
        // 等待一段时间后再次查询
        time.Sleep(1 * time.Second)
    }
}