
package main

import (
    "context"  // 提供上下文控制，用于超时和取消操作
    "fmt"     // 格式化输入输出
    "log"     // 日志记录
    "math/big" // 大整数处理，用于以太坊数值计算

    "github.com/ethereum/go-ethereum/accounts/abi/bind"  // 合约交互绑定
    "github.com/ethereum/go-ethereum/common"  // 通用类型（地址、哈希等）
    "github.com/ethereum/go-ethereum/ethclient"  // 以太坊客户端
    "basic/config" // 配置管理
    "basic/store"  // 自动生成的合约绑定包
)

const (
    contractAddr = "0x861e397E8A818A7D0270deA39EA27c6eBF918526"  // 已部署的Store合约地址
)

func main() {
    // 连接到以太坊执行层节点
    client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/qb1nMVhKSXEoHMlEWa75G")
    if err != nil {
        log.Fatal(err)  // 连接失败时终止程序
    }

    // 创建Store合约实例
    storeContract, err := store.NewStore(common.HexToAddress(contractAddr), client)
    if err != nil {
        log.Fatal(err)  // 合约实例化失败时终止
    }

    // 从配置文件加载私钥
    cfg := config.DefaultConfig()
    privateKey := cfg.GetPrivateKey() //basic/config

    // 准备要存储的键值对（固定32字节长度）
    var key [32]byte
    var value [32]byte

    // 将字符串复制到字节数组中
    copy(key[:], []byte("demo_save_key"))  // 复制键
    copy(value[:], []byte("demo_save_value11111"))  // 复制值

    // 创建交易授权器（Sepolia测试网chainID=11155111）
    opt, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(11155111))
    if err != nil {
        log.Fatal(err)  // 授权器创建失败时终止
    }

    // 调用合约的SetItem方法存储数据
    tx, err := storeContract.SetItem(opt, key, value)
    if err != nil {
        log.Fatal(err)  // 交易发送失败时终止
    }
    fmt.Println("tx hash:", tx.Hash().Hex())  // 打印交易哈希

    // 创建只读调用选项
    callOpt := &bind.CallOpts{Context: context.Background()}  // 使用默认上下文

    // 查询合约中存储的值
    valueInContract, err := storeContract.Items(callOpt, key)
    if err != nil {
        log.Fatal(err)  // 查询失败时终止
    }

    // 比较原始值和合约中存储的值是否相同
    fmt.Println("is value saving in contract equals to origin value:", valueInContract == value)
}