package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	store "basic/store"
)

func main() {
	// 连接到以太坊Sepolia测试网络的节点（通过Alchemy提供的API端点）
	client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/qb1nMVhKSXEoHMlEWa75G")
	if err != nil {
		log.Fatal(err) // 如果连接失败，立即终止程序并打印错误
	}

	// 以下是生成新私钥的示例代码（已注释掉）
	// privateKey, err := crypto.GenerateKey()
	// privateKeyBytes := crypto.FromECDSA(privateKey)
	// privateKeyHex := hex.EncodeToString(privateKeyBytes)
	// fmt.Println("Private Key:", privateKeyHex)

	// 从十六进制字符串加载已有的私钥（实际使用时替换<your private key>）
	privateKeyECDSA, err := crypto.HexToECDSA("3aaeb8bab0a2bc06e54ad1e79bd15762c75e703ae418255b7b32a2b37a499161")
	if err != nil {
		log.Fatal(err) // 如果私钥格式错误，终止程序
	}

	// 从私钥获取对应的公钥
	publicKey := privateKeyECDSA.Public()
	// 将公钥断言为ECDSA类型（以太坊使用的椭圆曲线算法）
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	// 从公钥推导出以太坊地址（这是你的账户地址）
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// 获取该地址的下一个可用nonce值（防止重复交易）
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	// 获取当前网络建议的gas价格
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 获取当前连接的区块链网络的ID（Sepolia测试网为11155111）
	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 创建交易授权器（包含私钥签名能力和网络ID）
	auth, err := bind.NewKeyedTransactorWithChainID(privateKeyECDSA, chainId)
	if err != nil {
		log.Fatal(err)
	}

	// 配置交易参数
	auth.Nonce = big.NewInt(int64(nonce)) // 设置交易序号
	auth.Value = big.NewInt(0)            // 转账金额（这里0表示不转账ETH）
	auth.GasLimit = uint64(300000)        // 设置gas上限
	auth.GasPrice = gasPrice              // 设置gas价格

	// 准备部署合约的初始化参数
	input := "1.0"
	// 部署Store合约（自动包含在store包中由abigen生成的代码）
	address, tx, instance, err := store.DeployStore(auth, client, input)
	if err != nil {
		log.Fatal(err)
	}

	// 打印新部署的合约地址
	fmt.Println("地址",address.Hex()) //0x861e397E8A818A7D0270deA39EA27c6eBF918526
	// 打印部署交易的哈希
	fmt.Println("交易哈希",tx.Hash().Hex()) //0x5d751b419484cdb09fbc4c167244803e67c27543b6664d35c2f09a0bc70820d4

	_ = instance // 暂时忽略合约实例（实际使用时可以通过它调用合约方法）
}
