package store

import (
	"bytes"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
)

// generating new storage calls API:
// OldMustDecodeNodeUnsafe()
// iter.MyGenLeafProof()

var emptyRoot = common.HexToHash("56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421")
var RMN = uint64(50000000) // root magic number
// 3-level root subtree: root, 16 children, 256 grandchildren
// magic number of 256 subtrees
var SubMNs = []uint64{RMN + 1, RMN + 2, RMN + 3, RMN + 4, RMN + 5, RMN + 6, RMN + 7, RMN + 8, RMN + 9, RMN + 10, RMN + 11, RMN + 12, RMN + 13, RMN + 14, RMN + 15, RMN + 16,
	RMN + 17, RMN + 18, RMN + 19, RMN + 20, RMN + 21, RMN + 22, RMN + 23, RMN + 24, RMN + 25, RMN + 26, RMN + 27, RMN + 28, RMN + 29, RMN + 30, RMN + 31, RMN + 32,
	RMN + 33, RMN + 34, RMN + 35, RMN + 36, RMN + 37, RMN + 38, RMN + 39, RMN + 40, RMN + 41, RMN + 42, RMN + 43, RMN + 44, RMN + 45, RMN + 46, RMN + 47, RMN + 48,
	RMN + 49, RMN + 50, RMN + 51, RMN + 52, RMN + 53, RMN + 54, RMN + 55, RMN + 56, RMN + 57, RMN + 58, RMN + 59, RMN + 60, RMN + 61, RMN + 62, RMN + 63, RMN + 64,
	RMN + 65, RMN + 66, RMN + 67, RMN + 68, RMN + 69, RMN + 70, RMN + 71, RMN + 72, RMN + 73, RMN + 74, RMN + 75, RMN + 76, RMN + 77, RMN + 78, RMN + 79, RMN + 80,
	RMN + 81, RMN + 82, RMN + 83, RMN + 84, RMN + 85, RMN + 86, RMN + 87, RMN + 88, RMN + 89, RMN + 90, RMN + 91, RMN + 92, RMN + 93, RMN + 94, RMN + 95, RMN + 96,
	RMN + 97, RMN + 98, RMN + 99, RMN + 100, RMN + 101, RMN + 102, RMN + 103, RMN + 104, RMN + 105, RMN + 106, RMN + 107, RMN + 108, RMN + 109, RMN + 110, RMN + 111, RMN + 112,
	RMN + 113, RMN + 114, RMN + 115, RMN + 116, RMN + 117, RMN + 118, RMN + 119, RMN + 120, RMN + 121, RMN + 122, RMN + 123, RMN + 124, RMN + 125, RMN + 126, RMN + 127, RMN + 128,
	RMN + 129, RMN + 130, RMN + 131, RMN + 132, RMN + 133, RMN + 134, RMN + 135, RMN + 136, RMN + 137, RMN + 138, RMN + 139, RMN + 140, RMN + 141, RMN + 142, RMN + 143, RMN + 144,
	RMN + 145, RMN + 146, RMN + 147, RMN + 148, RMN + 149, RMN + 150, RMN + 151, RMN + 152, RMN + 153, RMN + 154, RMN + 155, RMN + 156, RMN + 157, RMN + 158, RMN + 159, RMN + 160,
	RMN + 161, RMN + 162, RMN + 163, RMN + 164, RMN + 165, RMN + 166, RMN + 167, RMN + 168, RMN + 169, RMN + 170, RMN + 171, RMN + 172, RMN + 173, RMN + 174, RMN + 175, RMN + 176,
	RMN + 177, RMN + 178, RMN + 179, RMN + 180, RMN + 181, RMN + 182, RMN + 183, RMN + 184, RMN + 185, RMN + 186, RMN + 187, RMN + 188, RMN + 189, RMN + 190, RMN + 191, RMN + 192,
	RMN + 193, RMN + 194, RMN + 195, RMN + 196, RMN + 197, RMN + 198, RMN + 199, RMN + 200, RMN + 201, RMN + 202, RMN + 203, RMN + 204, RMN + 205, RMN + 206, RMN + 207, RMN + 208,
	RMN + 209, RMN + 210, RMN + 211, RMN + 212, RMN + 213, RMN + 214, RMN + 215, RMN + 216, RMN + 217, RMN + 218, RMN + 219, RMN + 220, RMN + 221, RMN + 222, RMN + 223, RMN + 224,
	RMN + 225, RMN + 226, RMN + 227, RMN + 228, RMN + 229, RMN + 230, RMN + 231, RMN + 232, RMN + 233, RMN + 234, RMN + 235, RMN + 236, RMN + 237, RMN + 238, RMN + 239, RMN + 240,
	RMN + 241, RMN + 242, RMN + 243, RMN + 244, RMN + 245, RMN + 246, RMN + 247, RMN + 248, RMN + 249, RMN + 250, RMN + 251, RMN + 252, RMN + 253, RMN + 254, RMN + 255, RMN + 256}

type proofList []string

func (n *proofList) Put(key []byte, value []byte) error {
	*n = append(*n, hexutil.Encode(value))
	return nil
}

func (n *proofList) Delete(key []byte) error {
	panic("not supported")
}

// read existing hash-based storage from key-vlaue db
// generate subtree-based MPT and persist it to key-value db
// each subtree has its unique prefix: the magic number
// all accounts are stored in the subtree
func generate_subtree_snapshot(chainDataPath string, newDBPath string, blockNumber uint64) {

	db, err := rawdb.NewPebbleDBDatabase(chainDataPath, 1024, 2000, "", true, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer db.Close()

	// 检查并创建新数据库目录
	err = os.MkdirAll(newDBPath, os.ModePerm)
	if err != nil {
		log.Fatalf("Failed to create directory %v: %v", newDBPath, err)
	}

	// 创建并打开新的 Pebble 数据库
	newDB, err := rawdb.NewPebbleDBDatabase(newDBPath, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", newDBPath, err)
	}
	defer newDB.Close()

	// blockNumber := uint64(700000)
	blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
	if blockHash == (common.Hash{}) {
		log.Fatalf("Failed to read hash for block %v", blockNumber)
	}
	selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
	if selected_block == nil {
		log.Fatalf("Failed to read the latest block")
	}

	config := triedb.HashDefaults
	triedb := triedb.NewDatabase(db, config)
	t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}

	var leafNodeNum int
	var validLeafNodeNum int

	iter, _ := t.NodeIterator(nil) // seek the closest node before the target path
	for iter.Next(true) {
		if iter.Leaf() {
			leafNodeNum++
			path := iter.Path()
			// path is 64 hex bytes + 1 suffix byte = keccak256(account address) + 0x10
			if len(path) == 65 && path[len(path)-1] == 0x10 {
				validLeafNodeNum++
				var accountProof proofList
				err := iter.MyGenLeafProof(&accountProof, newDB, blockNumber)
				if err != nil {
					log.Fatalf("Failed to generate proof for leaf node: %v", err)
				}

				if validLeafNodeNum%100 == 0 {
					fmt.Printf("iterate %d leaf nodes\n", leafNodeNum)
					fmt.Printf("valid leaf nodes: %d\n", validLeafNodeNum)
				}

			}
		}
	}

	fmt.Printf("Block %d, iterate %d leaf nodes, %d new subtree leaf\n", blockNumber, leafNodeNum, validLeafNodeNum)
}

// read existing hash-based storage from key-vlaue db
// generate subtree-based MPT and persist it to key-value db
// each subtree has its unique prefix: the magic number
// only changed accounts are stored in the subtree
func generate_subtree(chainDataPath string, newDBPath string, blockNumber uint64) {

	db, err := rawdb.NewPebbleDBDatabase(chainDataPath, 1024, 2000, "", true, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer db.Close()

	// 检查并创建新数据库目录
	err = os.MkdirAll(newDBPath, os.ModePerm)
	if err != nil {
		log.Fatalf("Failed to create directory %v: %v", newDBPath, err)
	}

	// 创建并打开新的 Pebble 数据库
	newDB, err := rawdb.NewPebbleDBDatabase(newDBPath, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", newDBPath, err)
	}
	defer newDB.Close()

	// blockNumber := uint64(700000)
	blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
	if blockHash == (common.Hash{}) {
		log.Fatalf("Failed to read hash for block %v", blockNumber)
	}
	selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
	if selected_block == nil {
		log.Fatalf("Failed to read the latest block")
	}

	// 创建账户集合，用于存储交易中涉及的账户地址
	accountSet := make(map[common.Address]bool)
	// 遍历所有交易，提取出 `from` 和 `to` 账户地址
	chainConfig := params.MainnetChainConfig
	blockTime := selected_block.Time()
	for _, tx := range selected_block.Transactions() {
		// 获取交易的 `from` 地址
		signer := types.MakeSigner(chainConfig, new(big.Int).SetUint64(blockNumber), blockTime)
		from, err := types.Sender(signer, tx)
		if err != nil {
			log.Fatalf("Failed to get sender: %v", err)
		} else {
			accountSet[from] = true
		}

		// 获取交易的 `to` 地址
		if tx.To() != nil {
			accountSet[*tx.To()] = true
		}
	}

	config := triedb.HashDefaults
	triedb := triedb.NewDatabase(db, config)
	t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}

	// check address in accountSet is in the leaf node
	for addr, _ := range accountSet {
		_, err := t.GetAccount(addr)
		if err != nil {
			log.Fatalf("Failed to get key: %v", err)
		}
	}

	// get path of all address in accountSet
	pathSet := make(map[[32]byte]bool) // 32 byte Keccak256 hash of account
	pathList := make([][]byte, 0)
	for addr, _ := range accountSet {
		path := crypto.Keccak256(addr.Bytes())
		var tmp1 [32]byte
		copy(tmp1[:], path)
		if _, exists := pathSet[tmp1]; exists {
			continue
		}
		pathSet[tmp1] = true
		pathList = append(pathList, path)
	}

	var leafNodeNum int
	var validLeafNodeNum int
	for _, target_path := range pathList {
		iter, _ := t.NodeIterator(target_path) // seek the closest node before the target path
		for iter.Next(true) {
			if iter.Leaf() {
				leafNodeNum++
				path := iter.Path()
				// path is 64 hex bytes + 1 suffix byte = keccak256(account address) + 0x10
				if len(path) == 65 && path[len(path)-1] == 0x10 {
					hexTargetPath := trie.KeybytesToHex(target_path)
					// compare path with hexTargetPath
					if bytes.Equal(path, hexTargetPath) {
						validLeafNodeNum++
						var accountProof proofList
						err := iter.MyGenLeafProof(&accountProof, newDB, blockNumber)
						if err != nil {
							log.Fatalf("Failed to generate proof for leaf node: %v", err)
						}

						if validLeafNodeNum%100 == 0 {
							fmt.Printf("iterate %d leaf nodes\n", leafNodeNum)
							fmt.Printf("valid leaf nodes: %d\n", validLeafNodeNum)
						}

						break
					}
				}
			}
		}
	}

	fmt.Printf("Block %d, iterate %d leaf nodes, %d new subtree leaf\n", blockNumber, leafNodeNum, validLeafNodeNum)
}

func Generate_subtree_range(startBlockNumber uint64, endBlockNumber uint64, chainDataPath string, newDBPath string) {

	db, err := rawdb.NewPebbleDBDatabase(chainDataPath, 1024, 2000, "", true, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer db.Close()

	// 检查并创建新数据库目录
	err = os.MkdirAll(newDBPath, os.ModePerm)
	if err != nil {
		log.Fatalf("Failed to create directory %v: %v", newDBPath, err)
	}

	// 创建并打开新的 Pebble 数据库
	newDB, err := rawdb.NewPebbleDBDatabase(newDBPath, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", newDBPath, err)
	}
	defer newDB.Close()

	// check latest block number
	latestBlockNumber := rawdb.ReadHeaderNumber(db, rawdb.ReadHeadBlockHash(db))
	if latestBlockNumber == nil {
		log.Fatalf("Failed to read the latest block number")
		return
	}
	fmt.Printf("Latest block number: %d\n", *latestBlockNumber)

	// check endBlockNumber
	if endBlockNumber > *latestBlockNumber {
		endBlockNumber = *latestBlockNumber
	}

	blockNumbers, blockHashes := rawdb.ReadAllCanonicalHashes(db, startBlockNumber, endBlockNumber, int(endBlockNumber-startBlockNumber)+1)
	// print first 3 and last 3 block numbers
	if len(blockNumbers) > 6 {
		for i := 0; i < 3; i++ {
			fmt.Printf("Block number: %d\n", blockNumbers[i])
		}
		for i := len(blockNumbers) - 3; i < len(blockNumbers); i++ {
			fmt.Printf("Block number: %d\n", blockNumbers[i])
		}
	}

	for i, blockNumber := range blockNumbers {
		// blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
		// if blockHash == (common.Hash{}) {
		// 	log.Fatalf("Failed to read hash for block %v", blockNumber)
		// }
		blockHash := blockHashes[i]
		selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
		if selected_block == nil {
			log.Fatalf("Failed to read the latest block")
		}

		// 创建账户集合，用于存储交易中涉及的账户地址
		accountSet := make(map[common.Address]bool)
		// 遍历所有交易，提取出 `from` 和 `to` 账户地址
		chainConfig := params.MainnetChainConfig
		blockTime := selected_block.Time()
		for _, tx := range selected_block.Transactions() {
			// 获取交易的 `from` 地址
			signer := types.MakeSigner(chainConfig, new(big.Int).SetUint64(blockNumber), blockTime)
			from, err := types.Sender(signer, tx)
			if err != nil {
				log.Fatalf("Failed to get sender: %v", err)
			} else {
				accountSet[from] = true
			}

			// 获取交易的 `to` 地址
			if tx.To() != nil {
				accountSet[*tx.To()] = true
			}
		}

		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(db, config)
		t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}

		// check address in accountSet is in the leaf node
		for addr, _ := range accountSet {
			_, err := t.GetAccount(addr)
			if err != nil {
				log.Fatalf("Failed to get key: %v", err)
			}
		}

		// get state key of all address in accountSet
		pathSet := make(map[[32]byte]bool) // 32 byte Keccak256 hash of account
		pathList := make([][]byte, 0)
		for addr, _ := range accountSet {
			path := crypto.Keccak256(addr.Bytes())
			var tmp1 [32]byte
			copy(tmp1[:], path)
			if _, exists := pathSet[tmp1]; exists {
				continue
			}
			pathSet[tmp1] = true
			pathList = append(pathList, path)
		}

		var leafNodeNum int
		var validLeafNodeNum int
		for _, target_path := range pathList {
			iter, _ := t.NodeIterator(target_path)
			for iter.Next(true) {
				if iter.Leaf() {
					leafNodeNum++
					path := iter.Path()
					// path is 64 hex bytes + 1 suffix byte = keccak256(account address) + 0x10
					if len(path) == 65 && path[len(path)-1] == 0x10 {
						// 检查 path 是否在 pathList 中
						hexTargetPath := trie.KeybytesToHex(target_path)
						if !bytes.Equal(path, hexTargetPath) {
							continue
						}

						validLeafNodeNum++
						var accountProof proofList
						err := iter.MyGenLeafProof(&accountProof, newDB, blockNumber)
						if err != nil {
							log.Fatalf("Failed to generate proof for leaf node: %v", err)
						}
						break
					}
				}
			}
		}

		log.Printf("Block %d, iterate %d leaf nodes, %d new subtree leaf\n", blockNumber, leafNodeNum, validLeafNodeNum)
	}
}
