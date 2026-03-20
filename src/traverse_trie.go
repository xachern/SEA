package main

import (
	"context"
	"fmt"
	"log"
	"myeth/histogram"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
)

func print_leaf_leveldb(chainDataPath string, startBlockNumber uint64, endBlockNumber uint64) {
	// 创建或打开文件
	// file, err := os.Create("leaf_addresses_str.json")
	// if err != nil {
	// 	log.Fatalf("Failed to create file: %v", err)
	// }
	// defer file.Close()
	fmt.Printf(("startBlockNumber: %d, endBlockNumber: %d\n"), startBlockNumber, endBlockNumber)
	db, err := rawdb.NewLevelDBDatabase(chainDataPath, 1024, 2000, "", true)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer db.Close()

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

	blockNumbers, _ := rawdb.ReadAllCanonicalHashes(db, startBlockNumber, endBlockNumber, 10)
	// print first 3 and last 3 block numbers
	for i := 0; i < 3; i++ {
		fmt.Printf("Block number: %d\n", blockNumbers[i])
	}
	for i := len(blockNumbers) - 3; i < len(blockNumbers); i++ {
		fmt.Printf("Block number: %d\n", blockNumbers[i])
	}
}
func print_leaf_pebbledb(chainDataPath string, startBlockNumber uint64, endBlockNumber uint64) {
	fmt.Printf(("startBlockNumber: %d, endBlockNumber: %d\n"), startBlockNumber, endBlockNumber)
	db, err := rawdb.NewPebbleDBDatabase(chainDataPath, 1024, 2000, "", true, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer db.Close()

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

	blockNumbers, _ := rawdb.ReadAllCanonicalHashes(db, startBlockNumber, endBlockNumber, int(endBlockNumber-startBlockNumber)+1)
	// print first 3 and last 3 block numbers
	for i := 0; i < 3; i++ {
		fmt.Printf("Block number: %d\n", blockNumbers[i])
	}
	for i := len(blockNumbers) - 3; i < len(blockNumbers); i++ {
		fmt.Printf("Block number: %d\n", blockNumbers[i])
	}

	return

	// blockNumber := uint64(700000)
	// blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
	// if blockHash == (common.Hash{}) {
	// 	log.Fatalf("Failed to read hash for block %v", blockNumber)
	// }
	// selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
	// if selected_block == nil {
	// 	log.Fatalf("Failed to read the latest block")
	// }

	// config := triedb.HashDefaults
	// triedb := triedb.NewDatabase(db, config)
	// t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
	// if err != nil {
	// 	log.Fatalf("new state trie: %s", err)
	// }

	// var leafNodeNum int
	// iter, _ := t.NodeIterator(nil)
	// for iter.Next(true) {
	// 	if iter.Leaf() {
	// 		leafNodeNum++

	// 		path := iter.Path()
	// 		// path is 64 hex bytes + 1 suffix byte = keccak256(account address) + 0x10

	// 		if len(path) == 65 && path[len(path)-1] == 0x10 {
	// 			addressHash := path[:64]
	// 			address := common.BytesToAddress(addressHash)
	// 			fmt.Printf("Account address: %s\n", address.Hex())

	// 			// 只取前64个字节
	// 			pathWithoutSuffix := path[:64]

	// 			// 将字节数组转换为hex字符串，并加上"0x"前缀
	// 			pathStr := "0x" + hex.EncodeToString(pathWithoutSuffix)
	// 			fmt.Printf("path: %s\n", pathStr)

	// 			// 直接将地址字符串写入文件，不带引号
	// 			file.WriteString(pathStr + "\n")
	// 		}

	// 		if leafNodeNum%100 == 0 {
	// 			fmt.Printf("parsed %d leaf nodes\n", leafNodeNum)
	// 		}
	// 	}
	// }
	// fmt.Printf("Totally generated %d leaf nodes\n", leafNodeNum)

}

func print_state_size(chainDataPath string, startBlockNumber uint64, endBlockNumber uint64) {
	fmt.Printf(("startBlockNumber: %d, endBlockNumber: %d\n"), startBlockNumber, endBlockNumber)
	db, err := rawdb.NewPebbleDBDatabase(chainDataPath, 1024, 2000, "", true, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer db.Close()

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
	fmt.Printf("Total block number: %d\n", len(blockNumbers))
	// print first 3 and last 3 block numbers
	// for i := 0; i < 3; i++ {
	// 	fmt.Printf("Block number: %d\n", blockNumbers[i])
	// }
	// for i := len(blockNumbers) - 3; i < len(blockNumbers); i++ {
	// 	fmt.Printf("Block number: %d\n", blockNumbers[i])
	// }

	config := triedb.HashDefaults
	triedb := triedb.NewDatabase(db, config)
	var total_size int
	for i, blockNumber := range blockNumbers {
		blockHash := blockHashes[i]
		selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
		if selected_block == nil {
			log.Fatalf("Failed to read the latest block")
		}

		t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}

		// stat_file_name := fmt.Sprintf("path_size_%d.csv", blockNumber)
		// get state size
		iter, _ := t.NodeIterator(nil)
		var stateSize int
		var nodeCount int
		// var current_node_size []int
		// var last_node_size []int
		// Histograms for the State Trie.
		// histPathSize := histogram.New[int]("State Trie - Path Size")
		var AccountNum int
		for iter.Next(true) {
			NodeBlob := iter.NodeBlob()
			nodeCount++
			stateSize += len(NodeBlob)
			// current_node_size = append(current_node_size, len(NodeBlob))
			// // pathElemSize = append(pathElemSize, len(NodeBlob))
			// if iter.Leaf() {
			// 	leafBlob := iter.LeafBlob()
			// 	stateSize += len(leafBlob)
			// 	current_node_size = current_node_size[:len(current_node_size)-1]
			// 	current_node_size = append(current_node_size, len(leafBlob))

			// 	AccountNum++
			// 	if last_node_size == nil {
			// 		last_node_size = current_node_size
			// 	} else {
			// 		// last_node_size: [common prefix hops], [last suffix hops]
			// 		// current_node_size: [current suffix hops]
			// 		diff_hops := len(current_node_size)
			// 		common_prefix_len := len(last_node_size) - diff_hops
			// 		common_node_size := last_node_size[:common_prefix_len]

			// 		current_node_size = append(common_node_size, current_node_size...)
			// 		last_node_size = current_node_size
			// 	}

			// 	pathSize := 0
			// 	for _, size := range current_node_size {
			// 		pathSize += size
			// 	}
			// 	histPathSize.Observe(pathSize)

			// 	pathTypes := toShortPathTypes(iter.Stack())
			// 	log.Printf("path size: %d\n", pathSize)
			// 	log.Printf("path elem size: %v\n", current_node_size)
			// 	log.Printf("path types: %v\n", pathTypes)

			// 	current_node_size = nil
			// }

			if AccountNum != 0 && AccountNum%1000 == 0 {
				// fmt.Printf("parsed %d accounts, total trie size %d byte\n", AccountNum, stateSize)
				// histPathSize.Print(os.Stdout)
				// Persist .csv.
				// histPathSize.ToCSV(stat_file_name)

				// break
			}
		}
		fmt.Printf("Block %d, %d accounts, state size: %d byte\n", blockNumber, AccountNum, stateSize)
		log.Printf("Block %d, %d accounts, state size: %d byte\n", blockNumber, AccountNum, stateSize)
		// Persist .csv.

		// histPathSize.ToCSV(stat_file_name)

		total_size += stateSize
	}
	fmt.Printf("start %d, end %d, Total state size: %d byte\n", startBlockNumber, endBlockNumber, total_size)

}

func start_analyzeTries(chainDataPath string, blockNumber uint64, reportIntvalSecond time.Duration) {
	ancientPath := filepath.Join(chainDataPath, "ancient")
	db, err := rawdb.Open(rawdb.OpenOptions{
		Type:              "leveldb",
		Directory:         chainDataPath,
		AncientsDirectory: ancientPath,
		Cache:             4096, // 4GB
		Handles:           200,
		Namespace:         "",
		ReadOnly:          true,
		Ephemeral:         false,
	})
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}

	//github.com/ethereum/go-ethereum/core/blockchain.go
	// cacheConfig := *defaultCacheConfig
	// chain, err := NewBlockChain(db, &cacheConfig, genesis, nil, ethash.NewFaker(), vm.Config{}, nil, nil)

	// Load block 4615935's state root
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

	ctx := context.Background()
	ctx, cls := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cls()

	depth_file_name := fmt.Sprintf("../statistics/trie_depth/statetrie_depth_%d.csv", blockNumber)
	pathTypes_file_name := fmt.Sprintf("../statistics/trie_depth/statetrie_pathtypes_%d.csv", blockNumber)
	analyzeTries(ctx, selected_block.Root(), t, triedb, reportIntvalSecond, depth_file_name, pathTypes_file_name)

	db.Close()
}

func analyzeTries(ctx context.Context, trieRoot common.Hash, t *trie.StateTrie, triedb *triedb.Database,
	reportIntvalSecond time.Duration,
	depth_file_name string, pathTypes_file_name string) {
	var leafNodes int
	// var storageTries int64
	lastReport := time.Now()

	// Histograms for the State Trie.
	histStateTrieDepths := histogram.New[int]("State Trie - Depths")
	histStatePathTypes := histogram.New[string]("State Trie - Path types")

	// Histograms for Storage Tries.
	// histStorageTrieDepths := histogram.New[int]("Storage Trie - Depths")
	// histStorageTriesNumSlots := histogram.New[int64]("Storage Trie - Number of used slots")

	iter, _ := t.NodeIterator(nil)
	for iter.Next(true) {
		if iter.Leaf() {
			leafNodes++

			// State Trie analysis.
			pathNodeTypes := iter.Stack()
			histStateTrieDepths.Observe(len(pathNodeTypes) - 1)
			histStatePathTypes.Observe(toShortPathTypes(pathNodeTypes))

			// Storage tries analysis.
			// var acc types.StateAccount
			// if err := rlp.DecodeBytes(iter.LeafBlob(), &acc); err != nil {
			// 	log.Fatalf("invalid account encountered during traversal: %s", err)
			// }
			// if acc.Root != emptyRoot {
			// 	storageTries++
			// 	id := trie.StorageTrieID(trieRoot, common.BytesToHash(iter.LeafKey()), acc.Root)
			// 	storageTrie, err := trie.NewStateTrie(id, triedb)
			// 	if err != nil {
			// 		log.Fatalf("failed to open storage trie: %s", err)
			// 	}

			// 	var storageTriesNumSlots, storageSlotCumDepth int64
			// 	storageIter, _ := storageTrie.NodeIterator(nil)
			// 	for storageIter.Next(true) {
			// 		if storageIter.Leaf() {
			// 			if ctx.Err() != nil {
			// 				break
			// 			}
			// 			storageTriesNumSlots += 1
			// 			pathNodeTypes := storageIter.Stack()
			// 			storageSlotCumDepth += int64(len(pathNodeTypes) - 1)
			// 		}
			// 	}
			// 	histStorageTrieDepths.Observe(int(storageSlotCumDepth / storageTriesNumSlots))
			// 	histStorageTriesNumSlots.Observe(storageTriesNumSlots)

			// 	if storageIter.Error() != nil {
			// 		log.Fatalf("Failed to traverse storage trie: %s", err)
			// 	}
			// }
		}

		// if time.Since(lastReport) > time.Minute*15 {
		if time.Since(lastReport) > time.Second*reportIntvalSecond {
			// State Trie stdout reports.
			// fmt.Printf("Walked %d (EOA + SC) accounts:\n", leafNodes)
			// histStateTrieDepths.Print(os.Stdout)
			// histStatePathTypes.Print(os.Stdout)
			// fmt.Println()

			// // Storage tries stdout reports.
			// // fmt.Printf("Walked %d Storage Tries:\n", storageTries)
			// // histStorageTrieDepths.Print(os.Stdout)
			// // histStorageTriesNumSlots.Print(os.Stdout)

			// fmt.Printf("-----\n\n")

			// lastReport = time.Now()

			// // Persist .csv.
			// // State Trie.
			// histStateTrieDepths.ToCSV(depth_file_name)
			// histStatePathTypes.ToCSV(pathTypes_file_name)

			// Storage Tries.
			// histStorageTrieDepths.ToCSV("storagetrie_depth.csv")
			// histStorageTriesNumSlots.ToCSV("storagetrie_numslots.csv")
		}

		if ctx.Err() != nil {
			return
		}
	}

	// State Trie stdout reports.
	fmt.Printf("Walked %d (EOA + SC) accounts:\n", leafNodes)
	histStateTrieDepths.Print(os.Stdout)
	// histStateTrieDepths.PrintAverage(os.Stdout)
	histStatePathTypes.Print(os.Stdout)
	fmt.Println()

	lastReport = time.Now()

	// Persist .csv.
	// State Trie.
	histStateTrieDepths.ToCSV(depth_file_name)
	histStatePathTypes.ToCSV(pathTypes_file_name)

	if iter.Error() != nil {
		log.Fatalf("iterating trie: %s", iter.Error())
	}
}

func toShortPathTypes(nodeTypes []string) string {
	var sb strings.Builder
	for i, nodeType := range nodeTypes[:len(nodeTypes)-1] {
		// leaf, extension, branch
		switch nodeType {
		case "*trie.shortNode":
			if i == len(nodeTypes)-2 {
				sb.WriteString("L.")
				continue
			}
			sb.WriteString("E.")
		case "*trie.fullNode":
			sb.WriteString("B.")
		default:
			panic("unkown node type")
		}
	}
	strPath := sb.String()

	return strPath[:len(strPath)-1]
}
