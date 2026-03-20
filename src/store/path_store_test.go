package store_test

import (
	"bytes"
	"fmt"
	"log"
	"math/big"
	"myeth/src/store"
	"os"
	"sort"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethdb"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
)

func Test_v1_1_find_longest_common_prefix(t *testing.T) {
	// Set up sample Keccak256 of Ethereum accounts (addresses)
	account := common.HexToAddress("0x1234567890abcdef1234567890abcdef12345678000000000000000000000000")
	accountList := []common.Address{
		common.HexToAddress("0x1234567890abcdef1234567890abcdef12345600000000000000000000000000"),
		common.HexToAddress("0x1234567890abcdef1234567890abcdef12340000000000000000000000000000"),
		common.HexToAddress("0x1234ef1234567890abcdef1234567890abcdef12000000000000000000000000"),
	}
	// Expected common prefix lengths
	expectedPrefixes := []int{
		19, // 19 bytes match
		18, // 18 bytes match
		2,  // No match
	}

	// Iterate over the accountList and check the common prefix
	for i, addr := range accountList {
		commonPrefix := store.LongestCommonPrefix(account.Bytes(), addr.Bytes())
		if commonPrefix != expectedPrefixes[i] {
			t.Fatalf("Expected prefix length %d, got %d", expectedPrefixes[i], commonPrefix)
		}
	}
}
func Test_v1_2_iterate_block_leveldb(t *testing.T) {
	// chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash_4m/geth/chaindata"
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"

	db, err := rawdb.NewLevelDBDatabase(chaindata_path, 1024, 2000, "", true)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	defer db.Close()

	latestBlockNumber := rawdb.ReadHeaderNumber(db, rawdb.ReadHeadBlockHash(db))
	if latestBlockNumber == nil {
		log.Fatalf("Failed to read the latest block number")
		return
	}
	fmt.Printf("Latest block number: %d\n", *latestBlockNumber)

	// iterate blocks
	startBlockNumber := uint64(1000000)
	endBlockNumber := uint64(4315000)
	blockNumbers, _ := rawdb.ReadAllCanonicalHashes(db, startBlockNumber, endBlockNumber, int(endBlockNumber-startBlockNumber)+1)
	if len(blockNumbers) == 0 {
		log.Fatalf("Failed to read block numbers")
		return
	}

	// print first 3 and last 3 block numbers
	if len(blockNumbers) > 6 {
		for i := 0; i < 3; i++ {
			fmt.Printf("Block number: %d\n", blockNumbers[i])
		}
		for i := len(blockNumbers) - 3; i < len(blockNumbers); i++ {
			fmt.Printf("Block number: %d\n", blockNumbers[i])
		}
	} else {
		for i := 0; i < len(blockNumbers); i++ {
			fmt.Printf("%d Block: %d\n", i, blockNumbers[i])
		}
	}
}

func Test_v1_2_iterate_block_pebbledb(t *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"

	db, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	defer db.Close()

	latestBlockNumber := rawdb.ReadHeaderNumber(db, rawdb.ReadHeadBlockHash(db))
	if latestBlockNumber == nil {
		log.Fatalf("Failed to read the latest block number")
		return
	}
	fmt.Printf("Latest block number: %d\n", *latestBlockNumber)

	// iterate blocks
	startBlockNumber := uint64(1000000)
	endBlockNumber := uint64(4315000)
	blockNumbers, _ := rawdb.ReadAllCanonicalHashes(db, startBlockNumber, endBlockNumber, int(endBlockNumber-startBlockNumber)+1)
	if len(blockNumbers) == 0 {
		log.Fatalf("Failed to read block numbers")
		return
	}

	// print first 3 and last 3 block numbers
	if len(blockNumbers) > 6 {
		for i := 0; i < 3; i++ {
			fmt.Printf("Block number: %d\n", blockNumbers[i])
		}
		for i := len(blockNumbers) - 3; i < len(blockNumbers); i++ {
			fmt.Printf("Block number: %d\n", blockNumbers[i])
		}
	} else {
		for i := 0; i < len(blockNumbers); i++ {
			fmt.Printf("%d Block: %d\n", i, blockNumbers[i])
		}
	}
}

/*
func Test_v1_generate_path_store_leveldb(t *testing.T) {
	blockNumber := uint64(4315000)
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash_4m/geth/chaindata"
	new_db_path := "/media/cxa/4T_ETH/eth/eth_hash_4m/geth/chaindata_path_store"
	// os delete new_db_path directory
	err := os.RemoveAll(new_db_path)
	if err != nil {
		fmt.Printf("Error deleting directory: %v\n", err)
	}

	store.Start_gen_path_store_leveldb(chaindata_path, new_db_path, blockNumber, blockNumber+1)

	// read from original db
	original_proofs := store.Get_proof_from_original_store_leveldb(blockNumber, chaindata_path)

	// compare with path store
	oldDB, err := rawdb.NewLevelDBDatabase(chaindata_path, 1024, 2000, "", true)
	if err != nil {
		t.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	newDB, err := rawdb.NewLevelDBDatabase(new_db_path, 1024, 2000, "", true)
	if err != nil {
		t.Fatalf("Failed to open database at %v: %v", new_db_path, err)
	}
	defer newDB.Close()

	for addr, proof := range original_proofs {
		// log.Printf("Checking address %v\n", addr.Hex())
		new_proof := store.Point_read_proof_wo_decode_path_store(addr, blockNumber, newDB, oldDB)
		if len(new_proof) != len(proof) {
			t.Fatalf("Different length of proof for address %v: %d vs %d", addr.Hex(), len(new_proof), len(proof))
		}
		for i := 0; i < len(proof); i++ {
			original_node_bytes := trie.MyNodeToBytes(proof[i])
			if !bytes.Equal(original_node_bytes, new_proof[i]) {
				t.Fatalf("Different proof for address %v, node %d", addr.Hex(), i)
			}
		}
	}
}
*/

func Test_v1_3_history_block_pebbeldb(t *testing.T) {
	// block [1912208, 2002207]
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"

	db, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	defer db.Close()

	latestBlockNumber := rawdb.ReadHeaderNumber(db, rawdb.ReadHeadBlockHash(db))
	if latestBlockNumber == nil {
		log.Fatalf("Failed to read the latest block number")
		return
	}
	fmt.Printf("Latest block number: %d\n", *latestBlockNumber)

	// iterate blocks
	startBlockNumber := uint64(0)
	endBlockNumber := uint64(3000000)
	blockNumbers, _ := rawdb.ReadAllCanonicalHashes(db, startBlockNumber, endBlockNumber, int(endBlockNumber-startBlockNumber)+1)
	if len(blockNumbers) == 0 {
		log.Fatalf("Failed to read block numbers")
		return
	}

	// print first 3 and last 3 block numbers
	if len(blockNumbers) > 6 {
		for i := 0; i < 3; i++ {
			fmt.Printf("Block number: %d\n", blockNumbers[i])
		}
		for i := len(blockNumbers) - 3; i < len(blockNumbers); i++ {
			fmt.Printf("Block number: %d\n", blockNumbers[i])
		}
	} else {
		for i := 0; i < len(blockNumbers); i++ {
			fmt.Printf("%d Block: %d\n", i, blockNumbers[i])
		}
	}
}

// check leaf node is identified by state version
func Test_v1_4_check_state_leafNode_original_store_pebbeldb_1(t *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	db, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		t.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	// account 0x104994F45d9D697ca104e5704A7b77D7FeC3537c
	// version list : 2000000,2478384,2632511

	account := common.HexToAddress("0x104994F45d9D697ca104e5704A7b77D7FeC3537c")
	accountKey := trie.AddressToStateKey(account)
	accountHexPath := trie.AddressToStateHexNibbles(account)

	// for each query: addr, blk
	// data block [1912208, 2002207]
	startBlockNumber := uint64(2000000)
	endBlockNumber := uint64(2000000 + 20)
	type LeafNode struct {
		path []byte
		key  []byte
		blob []byte
	}
	var leafNodes []LeafNode
	// for each block in range, earch state trie for leaf node
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		if blockNumber%5 == 0 {
			fmt.Printf("Block number: %d\n", blockNumber)
		}
		blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
		selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
		if selected_block == nil {
			t.Fatalf("Failed to read block %d", blockNumber)
		}
		// state trie root
		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(db, config)
		trieId := trie.StateTrieID(selected_block.Root())
		t, err := trie.NewStateTrie(trieId, triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}
		// get leaf node
		iter, err := t.NodeIterator(accountKey)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
		}
		for iter.Next(true) {
			if iter.Leaf() {
				path := iter.Path()
				// path is 64 hex bytes + 1 suffix byte = keccak256(account address) + 0x10
				if len(path) == 65 && path[len(path)-1] == 0x10 {
					if !bytes.Equal(accountHexPath, path) {
						continue
					}
					node := LeafNode{path: path, key: iter.LeafKey(), blob: iter.LeafBlob()}
					leafNodes = append(leafNodes, node)
					break
				}
			}
		}
	}

	fmt.Printf("Leaf node number: %d\n", len(leafNodes))

	// print leafNodes path and block number
	// for i := 0; i < len(leafNodes); i++ {
	// 	fmt.Printf("%d, Block %d: %v\n", i, int(startBlockNumber)+i, leafNodes[i].path)
	// }

	// compare leaf nodes
	for i := 1; i < len(leafNodes); i++ {
		baseLeafNode := leafNodes[i-1]
		if !bytes.Equal(baseLeafNode.path, leafNodes[i].path) ||
			!bytes.Equal(baseLeafNode.key, leafNodes[i].key) ||
			!bytes.Equal(baseLeafNode.blob, leafNodes[i].blob) {
			fmt.Printf("Different leaf node key at block %d", int(startBlockNumber)+i)
			fmt.Printf("want path\t: %v", baseLeafNode.path)
			fmt.Printf("get path\t: %v", leafNodes[i].path)
			fmt.Printf("want key\t: %v", baseLeafNode.key)
			fmt.Printf("get key\t: %v", leafNodes[i].key)
			fmt.Printf("want blob\t: %v", baseLeafNode.blob)
			fmt.Printf("get blob\t: %v", leafNodes[i].blob)
		}
	}
	fmt.Printf("ok")
}

// 获取最大且小于或等于 blockNumber 的版本索引
func findVersionIndex(new_version_lists []uint64, blockNumber uint64) int {
	// 使用 sort.Search 查找第一个 > blockNumber 的索引
	pos := sort.Search(len(new_version_lists), func(i int) bool {
		return new_version_lists[i] > blockNumber
	})

	// 如果 pos 为 0，说明所有版本都比 blockNumber 大
	if pos == 0 {
		return 0
	}
	// 否则返回前一个位置（即最大且 <= blockNumber 的位置）
	return pos - 1
}

// check leaf node is identified by state version
// /usr/local/go/bin/go test -v -timeout 600s -run ^Test_check_state_leafNode_original_store_pebbeldb_2$ myeth/src/store
func Test_v1_5_check_state_leafNode_original_store_pebbeldb_2(test *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	db, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	// account 0x32Be343B94f860124dC4fEe278FDCBD38C102D88
	// version list : [1934530, 1934545, 1934549, 1934550, 1934556, 1934557, 1934561, 1934567, 1934572, 1934584, 1934585, 1934586, 1934588, 1934591, 1934593, 1934594, 1934598, 1934602]

	// account 0xea674fdde714fd979de3edf0f56aa9716b898ec8
	// [1990005, 1990006, 1990008, 1990013, 1990014, 1990022, 1990023, 1990025, 1990026, 1990033, 1990034, 1990036, 1990038, 1990041, 1990042, 1990044, 1990048, 1990057, 1990070, 1990090, 1990102, 1990103, 1990115, 1990141, 1990142, 1990143, 1990149, 1990150, 1990151, 1990152, 1990153, 1990154, 1990155, 1990157, 1990158, 1990161, 1990162, 1990166, 1990167, 1990178, 1990182, 1990183, 1990184, 1990190, 1990191, 1990193, 1990196, 1990201, 1990202, 1990203, 1990222, 1990230, 1990231, 1990232, 1990245, 1990256, 1990257, 1990261]
	account := common.HexToAddress("0xea674fdde714fd979de3edf0f56aa9716b898ec8")
	accountKey := trie.AddressToStateKey(account)
	accountHexPath := trie.AddressToStateHexNibbles(account)
	// accountCompactKey := trie.AddressToStateCompactKey(account)
	// version_list := []uint64{1990005, 1990006, 1990008, 1990013, 1990014, 1990022, 1990023, 1990025, 1990026, 1990033, 1990034, 1990036, 1990038, 1990041, 1990042, 1990044, 1990048, 1990057, 1990070, 1990090, 1990102, 1990103, 1990115, 1990141, 1990142, 1990143, 1990149, 1990150, 1990151, 1990152, 1990153, 1990154, 1990155, 1990157, 1990158, 1990161, 1990162, 1990166, 1990167, 1990178, 1990182, 1990183, 1990184, 1990190, 1990191, 1990193, 1990196, 1990201, 1990202, 1990203, 1990222, 1990230, 1990231, 1990232, 1990245, 1990256, 1990257, 1990261}

	// for each query: addr, blk
	// data block [1912208, 2002207]
	startBlockNumber := uint64(1990005)
	endBlockNumber := uint64(1990261)
	type LeafNode struct {
		path []byte
		key  []byte
		blob []byte
	}
	leafNodes := make(map[uint64]LeafNode)
	states := make(map[uint64]*types.StateAccount)
	new_version_lists := make([]uint64, 0) // based on comparing states
	var last_state *types.StateAccount
	// for each block in range, earch state trie for leaf node
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		if blockNumber%10 == 0 {
			fmt.Printf("Block number: %d\n", blockNumber)
		}
		blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
		selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
		if selected_block == nil {
			test.Fatalf("Failed to read block %d", blockNumber)
		}
		// state trie root
		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(db, config)
		trieId := trie.StateTrieID(selected_block.Root())
		t, err := trie.NewStateTrie(trieId, triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}
		accState, err := t.GetAccount(account)
		if err != nil {
			log.Fatalf("Failed to get account: %v", err)
		}
		if accState == nil {
			log.Fatalf("Failed to get account state")
		}
		states[blockNumber] = accState
		if last_state == nil {
			last_state = accState
			new_version_lists = append(new_version_lists, blockNumber)
		} else {
			if !trie.CompareStateAccount(last_state, accState) {
				// if last_state.Nonce != accState.Nonce {
				// 	fmt.Printf("old nonce\t: %v\n", last_state.Nonce)
				// 	fmt.Printf("new nonce\t: %v\n", accState.Nonce)
				// }
				// if last_state.Balance.Cmp(accState.Balance) != 0 {
				// 	fmt.Printf("old balance\t: %v\n", last_state.Balance)
				// 	fmt.Printf("new balance\t: %v\n", accState.Balance)
				// }
				// if last_state.Root != accState.Root {
				// 	fmt.Printf("old root\t: %v\n", last_state.Root)
				// 	fmt.Printf("new root\t: %v\n", accState.Root)
				// }
				// if !bytes.Equal(last_state.CodeHash, accState.CodeHash) {
				// 	fmt.Printf("old code hash\t: %v\n", last_state.CodeHash)
				// 	fmt.Printf("new code hash\t: %v\n", accState.CodeHash)
				// }
				// fmt.Printf("New state at block %d\n", blockNumber)
				last_state = accState.Copy() // 使用 Copy 函数创建深度复制
				if !trie.CompareStateAccount(last_state, accState) {
					test.Fatalf("Bad copy last_state at %d", blockNumber)
				}
				new_version_lists = append(new_version_lists, blockNumber)
			}
		}
		// get leaf node
		iter, err := t.NodeIterator(accountKey)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
		}
		for iter.Next(true) {
			if iter.Leaf() {
				path := iter.Path()
				// path is 64 hex bytes + 1 suffix byte = keccak256(account address) + 0x10
				if len(path) == 65 && path[len(path)-1] == 0x10 {
					if !bytes.Equal(accountHexPath, path) {
						continue
					}
					node := LeafNode{path: path, key: iter.LeafKey(), blob: iter.LeafBlob()}
					leafNodes[blockNumber] = node
					break
				}
			}
		}
	}
	// sort version list
	sort.Slice(new_version_lists, func(i, j int) bool { return new_version_lists[i] < new_version_lists[j] })

	fmt.Printf("%d version: ", len(new_version_lists))
	if len(new_version_lists) <= 6 {
		for i := 0; i < len(new_version_lists); i++ {
			fmt.Printf("%d,", new_version_lists[i])
		}
	} else {
		for i := 0; i < 3; i++ {
			fmt.Printf("%d,", new_version_lists[i])
		}
		fmt.Printf("...")
		for i := len(new_version_lists) - 3; i < len(new_version_lists); i++ {
			fmt.Printf("%d,", new_version_lists[i])
		}
	}
	fmt.Printf("\n")

	// check states
	version_index := 0
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		// 找到最大的 <= blockNumber 的version
		version_index = findVersionIndex(new_version_lists, blockNumber)
		baseState := states[new_version_lists[version_index]]
		state := states[blockNumber]
		if !trie.CompareStateAccount(baseState, state) {
			test.Fatalf("Different state, block %d, base %d\n", blockNumber, new_version_lists[version_index])
		}
	}
	// fmt.Printf("Leaf node number: %d\n", len(leafNodes))
	// compare leaf nodes
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		// 找到最大的 <= blockNumber 的version
		version_index = findVersionIndex(new_version_lists, blockNumber)
		baseLeafNode := leafNodes[new_version_lists[version_index]]
		leafNode := leafNodes[blockNumber]
		if !bytes.Equal(baseLeafNode.path, leafNode.path) ||
			!bytes.Equal(baseLeafNode.key, leafNode.key) ||
			!bytes.Equal(baseLeafNode.blob, leafNode.blob) {
			test.Fatalf("Different leaf node key at block %d\n", blockNumber)
		}
	}
}

// /usr/local/go/bin/go test -v -timeout 1800s -run ^Test_check_state_leafNode_original_store_pebbeldb_3_contract$ myeth/src/store
func Test_v1_6_check_state_leafNode_original_store_pebbeldb_3_contract(test *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	db, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	// account 0x2168EA6aE682C6E4bde9112c3C01511600f541dA
	// version list : [1927210,1932749,1938567,1944557,1949547,	1955472,1959708,1960875,1964465,1969965,1975343,1980548,1985629,1990288,1995312,1999999]

	account := common.HexToAddress("0x2168EA6aE682C6E4bde9112c3C01511600f541dA")
	accountKey := trie.AddressToStateKey(account)
	accountHexPath := trie.AddressToStateHexNibbles(account)
	// version_list := []uint64{1927210, 1932749, 1938567, 1944557, 1949547}

	// for each query: addr, blk
	// data block [1912208, 2002207]
	startBlockNumber := uint64(1927210)
	endBlockNumber := uint64(1949547)
	type LeafNode struct {
		path []byte
		key  []byte
		blob []byte
	}
	leafNodes := make(map[uint64]LeafNode)
	states := make(map[uint64]*types.StateAccount)
	new_version_lists := make([]uint64, 0) // based on comparing states
	var last_state *types.StateAccount
	// for each block in range, earch state trie for leaf node
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		if blockNumber%10 == 0 {
			fmt.Printf("Block number: %d\n", blockNumber)
		}
		blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
		selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
		if selected_block == nil {
			test.Fatalf("Failed to read block %d", blockNumber)
		}
		// state trie root
		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(db, config)
		trieId := trie.StateTrieID(selected_block.Root())
		t, err := trie.NewStateTrie(trieId, triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}
		accState, err := t.GetAccount(account)
		if err != nil {
			log.Fatalf("Failed to get account: %v", err)
		}
		if accState == nil {
			log.Fatalf("Failed to get account state")
		}
		states[blockNumber] = accState
		if last_state == nil {
			last_state = accState
			new_version_lists = append(new_version_lists, blockNumber)
		} else {
			if !trie.CompareStateAccount(last_state, accState) {
				// if last_state.Nonce != accState.Nonce {
				// 	fmt.Printf("old nonce\t: %v\n", last_state.Nonce)
				// 	fmt.Printf("new nonce\t: %v\n", accState.Nonce)
				// }
				// if last_state.Balance.Cmp(accState.Balance) != 0 {
				// 	fmt.Printf("old balance\t: %v\n", last_state.Balance)
				// 	fmt.Printf("new balance\t: %v\n", accState.Balance)
				// }
				// if last_state.Root != accState.Root {
				// 	fmt.Printf("old root\t: %v\n", last_state.Root)
				// 	fmt.Printf("new root\t: %v\n", accState.Root)
				// }
				// if !bytes.Equal(last_state.CodeHash, accState.CodeHash) {
				// 	fmt.Printf("old code hash\t: %v\n", last_state.CodeHash)
				// 	fmt.Printf("new code hash\t: %v\n", accState.CodeHash)
				// }
				// fmt.Printf("New state at block %d\n", blockNumber)
				last_state = accState.Copy() // 使用 Copy 函数创建深度复制
				if !trie.CompareStateAccount(last_state, accState) {
					test.Fatalf("Bad copy last_state at %d", blockNumber)
				}
				new_version_lists = append(new_version_lists, blockNumber)
			}
		}
		// get leaf node
		iter, err := t.NodeIterator(accountKey)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
		}
		for iter.Next(true) {
			if iter.Leaf() {
				path := iter.Path()
				// path is 64 hex bytes + 1 suffix byte = keccak256(account address) + 0x10
				if len(path) == 65 && path[len(path)-1] == 0x10 {
					if !bytes.Equal(accountHexPath, path) {
						continue
					}
					node := LeafNode{path: path, key: iter.LeafKey(), blob: iter.LeafBlob()}
					leafNodes[blockNumber] = node
					break
				}
			}
		}
	}
	// sort version list
	sort.Slice(new_version_lists, func(i, j int) bool { return new_version_lists[i] < new_version_lists[j] })

	fmt.Printf("%d version: ", len(new_version_lists))
	if len(new_version_lists) <= 6 {
		for i := 0; i < len(new_version_lists); i++ {
			fmt.Printf("%d,", new_version_lists[i])
		}
	} else {
		for i := 0; i < 3; i++ {
			fmt.Printf("%d,", new_version_lists[i])
		}
		fmt.Printf("...")
		for i := len(new_version_lists) - 3; i < len(new_version_lists); i++ {
			fmt.Printf("%d,", new_version_lists[i])
		}
	}
	fmt.Printf("\n")

	// check states
	version_index := 0
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		// 找到最大的 <= blockNumber 的version
		version_index = findVersionIndex(new_version_lists, blockNumber)
		baseState := states[new_version_lists[version_index]]
		state := states[blockNumber]
		if !trie.CompareStateAccount(baseState, state) {
			test.Fatalf("Different state, block %d, base %d\n", blockNumber, new_version_lists[version_index])
		}
	}
	// fmt.Printf("Leaf node number: %d\n", len(leafNodes))
	// compare leaf nodes
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		// 找到最大的 <= blockNumber 的version
		version_index = findVersionIndex(new_version_lists, blockNumber)
		baseLeafNode := leafNodes[new_version_lists[version_index]]
		leafNode := leafNodes[blockNumber]
		if !bytes.Equal(baseLeafNode.path, leafNode.path) ||
			!bytes.Equal(baseLeafNode.key, leafNode.key) ||
			!bytes.Equal(baseLeafNode.blob, leafNode.blob) {
			test.Fatalf("Different leaf node key at block %d\n", blockNumber)
		}
	}
}

func check_state_leafNode_original_store_pebbeldb(account common.Address, startBlockNumber uint64, endBlockNumber uint64,
	db ethdb.Database, test *testing.T) bool {
	accountKey := trie.AddressToStateKey(account)
	accountHexPath := trie.AddressToStateHexNibbles(account)
	type LeafNode struct {
		path []byte
		key  []byte
		blob []byte
	}
	leafNodes := make(map[uint64]LeafNode)
	states := make(map[uint64]*types.StateAccount)
	new_version_lists := make([]uint64, 0) // based on comparing states
	var last_state *types.StateAccount
	// for each block in range, earch state trie for leaf node
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		// if blockNumber%10 == 0 {
		// 	fmt.Printf("Block number: %d\n", blockNumber)
		// }
		blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
		selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
		if selected_block == nil {
			log.Printf("Failed to read block %d", blockNumber)
			return true
		}
		// state trie root
		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(db, config)
		trieId := trie.StateTrieID(selected_block.Root())
		t, err := trie.NewStateTrie(trieId, triedb)
		if err != nil {
			log.Printf("new state trie err: %s", err)
			return true
		}
		accState, err := t.GetAccount(account)
		if err != nil {
			log.Printf("Failed to get account: %v", err)
			return true
		}
		if accState == nil { // skip this account
			log.Printf("Failed to get account state")
			return true
		}
		states[blockNumber] = accState
		if last_state == nil {
			last_state = accState
			new_version_lists = append(new_version_lists, blockNumber)
		} else {
			if !trie.CompareStateAccount(last_state, accState) {
				last_state = accState.Copy() // 使用 Copy 函数创建深度复制
				if !trie.CompareStateAccount(last_state, accState) {
					test.Fatalf("Bad copy last_state at %d", blockNumber)
				}
				new_version_lists = append(new_version_lists, blockNumber)
			}
		}
		// get leaf node
		iter, err := t.NodeIterator(accountKey)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
			return true
		}
		for iter.Next(true) {
			if iter.Leaf() {
				path := iter.Path()
				// path is 64 hex bytes + 1 suffix byte = keccak256(account address) + 0x10
				if len(path) == 65 && path[len(path)-1] == 0x10 {
					if !bytes.Equal(accountHexPath, path) {
						continue
					}
					node := LeafNode{path: path, key: iter.LeafKey(), blob: iter.LeafBlob()}
					leafNodes[blockNumber] = node
					break
				}
			}
		}
	}
	// sort version list
	sort.Slice(new_version_lists, func(i, j int) bool { return new_version_lists[i] < new_version_lists[j] })

	fmt.Printf("%d version: ", len(new_version_lists))
	for i := 0; i < len(new_version_lists); i++ {
		fmt.Printf("%d,", new_version_lists[i])
	}
	// if len(new_version_lists) <= 6 {
	// 	for i := 0; i < len(new_version_lists); i++ {
	// 		fmt.Printf("%d,", new_version_lists[i])
	// 	}
	// } else {
	// 	for i := 0; i < 3; i++ {
	// 		fmt.Printf("%d,", new_version_lists[i])
	// 	}
	// 	fmt.Printf("...")
	// 	for i := len(new_version_lists) - 3; i < len(new_version_lists); i++ {
	// 		fmt.Printf("%d,", new_version_lists[i])
	// 	}
	// }
	fmt.Printf("\n")

	// check states
	version_index := 0
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		// 找到最大的 <= blockNumber 的version
		version_index = findVersionIndex(new_version_lists, blockNumber)
		baseState := states[new_version_lists[version_index]]
		state := states[blockNumber]
		if !trie.CompareStateAccount(baseState, state) {
			test.Fatalf("Different state, block %d, base %d\n", blockNumber, new_version_lists[version_index])
		}
	}
	// fmt.Printf("Leaf node number: %d\n", len(leafNodes))
	// compare leaf nodes
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		// 找到最大的 <= blockNumber 的version
		version_index = findVersionIndex(new_version_lists, blockNumber)
		baseLeafNode := leafNodes[new_version_lists[version_index]]
		leafNode := leafNodes[blockNumber]
		if !bytes.Equal(baseLeafNode.path, leafNode.path) ||
			!bytes.Equal(baseLeafNode.key, leafNode.key) ||
			!bytes.Equal(baseLeafNode.blob, leafNode.blob) {
			test.Fatalf("Different leaf node key at block %d\n", blockNumber)
		}
	}
	return true
}

// /usr/local/go/bin/go test -v -timeout 6000s -run ^Test_state_leafNode_consistency_4_all_accounts$ myeth/src/store
func Test_v1_8_state_leafNode_consistency_4_all_accounts(test *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	db, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	// for each query: addr, blk
	// data block [1912208, 2002207]
	startBlockNumber := uint64(1990000)
	endBlockNumber := uint64(1990000 + 5000)
	accountSet := make(map[common.Address]bool)
	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
		selected_block := rawdb.ReadBlock(db, rawdb.ReadCanonicalHash(db, blockNumber), blockNumber)
		if selected_block == nil {
			test.Fatalf("Failed to read block %d", blockNumber)
		}
		// iterate transactions and accounts
		chainConfig := params.MainnetChainConfig
		blockTime := selected_block.Time()
		for _, tx := range selected_block.Transactions() {
			// extract from account
			signer := types.MakeSigner(chainConfig, new(big.Int).SetUint64(blockNumber), blockTime)
			from, err := types.Sender(signer, tx)
			if err != nil {
				log.Fatalf("Failed to get sender: %v", err)
			} else {
				accountSet[from] = true
			}
			// to account
			if tx.To() != nil {
				accountSet[*tx.To()] = true
			}
		}
	}
	fmt.Printf("Total accounts: %d\n", len(accountSet))

	// check state leaf node
	cnt := 0
	for account := range accountSet {
		if !check_state_leafNode_original_store_pebbeldb(account, startBlockNumber, endBlockNumber, db, test) {
			test.Fatalf("Failed to check state leaf node for account %v", account.Hex())
		}
		cnt++
		if cnt%10 == 0 {
			fmt.Printf("Checked %d account\n", cnt)
		}
	}
}

// /usr/local/go/bin/go test -v -timeout 300s -run ^Test_state_leafNode_consistency_5_contract_pure_function$ myeth/src/store
// pure function donot change state, donot change leafnode
func Test_v1_9_state_leafNode_consistency_5_contract_pure_function(test *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	db, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	// for each query: addr, blk
	// data block [1912208, 2002207]

	// The DAO contract
	// address 0xBB9bc244D798123fDe783fCc1C72d3Bb8C189413
	// create at block 	1599438
	// pure function: balanceOf
	// function balanceOf(address _owner) constant returns (uint256 balance) {
	//     return balances[_owner];
	// }
	// call pure function, block 1781874, 1781875, 1781876,1781879

	account := common.HexToAddress("0xBB9bc244D798123fDe783fCc1C72d3Bb8C189413")
	startBlockNumber := uint64(1990000)
	endBlockNumber := uint64(1990000 + 200)

	// check state leaf node
	if !check_state_leafNode_original_store_pebbeldb(account, startBlockNumber, endBlockNumber, db, test) {
		test.Fatalf("Failed to check state leaf node for account %v", account.Hex())
	}
}

// for multi-version path-store
func Test_v1_10_check_childPointer(test *testing.T) {
	// find a path with multiple version nodes
	// read old node, generate new node, encode, decode, check pointer

	//blocks := []uint64{1990016, 1990017}

	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/tmp_path_store"
	new_db_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	oldDB, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	// delete and create dir_for_path_store
	err = os.RemoveAll(dir_for_path_store)
	if err != nil {
		test.Fatalf("Failed to remove directory %v: %v", dir_for_path_store, err)
	}
	err = os.MkdirAll(dir_for_path_store, os.ModePerm)
	if err != nil {
		test.Fatalf("Failed to create directory %v: %v", dir_for_path_store, err)
	}
	// 检查并创建新数据库目录
	err = os.MkdirAll(new_db_path, os.ModePerm)
	if err != nil {
		test.Fatalf("Failed to create directory %v: %v", new_db_path, err)
	}
	newDB, err := rawdb.NewPebbleDBDatabase(new_db_path, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", new_db_path, err)
	}
	defer newDB.Close()
	err = os.MkdirAll(prev_block_triedb_path, os.ModePerm)
	if err != nil {
		test.Fatalf("Failed to create directory %v: %v", prev_block_triedb_path, err)
	}
	prevBlockTrieDB, err := rawdb.NewPebbleDBDatabase(prev_block_triedb_path, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", prev_block_triedb_path, err)
	}
	defer prevBlockTrieDB.Close()
	err = os.MkdirAll(verionlist_db_path, os.ModePerm)
	if err != nil {
		test.Fatalf("Failed to create directory %v: %v", verionlist_db_path, err)
	}
	versionListDB, err := rawdb.NewPebbleDBDatabase(verionlist_db_path, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", verionlist_db_path, err)
	}
	defer versionListDB.Close()

	//memory_pool
	memory_pool := store.NewMyMemoryPool(5000, 5000, newDB, versionListDB)
	defer memory_pool.Force_Flush()
	// generate a partial snapshot at block 1990016
	// partial trie between 0x7C04d98af1D44DB525491834eFA14121ac7073B1 and 0x2a65Aca4D5fC5B5C859090a6c34d164135398226
	{
		blockNumber := uint64(1990016)
		blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
		selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
		if selected_block == nil {
			test.Fatalf("Failed to read block %d", blockNumber)
		}

		// state trie
		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(oldDB, config)
		t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}

		// iterate leaf nodes
		// 1.convert old node to new proof node
		// 2.update prevBlockTrieDB
		// 3.build versionlist for all nodes
		start_account := common.HexToAddress("0x7C04d98af1D44DB525491834eFA14121ac7073B1")
		start_accountHex := trie.AddressToStateHexNibbles(start_account)
		end_account := common.HexToAddress("0x2a65Aca4D5fC5B5C859090a6c34d164135398226")
		end_accountHex := trie.AddressToStateHexNibbles(end_account)
		snapshot_accountHexs := make([][]byte, 2)
		iter, err := t.NodeIterator(start_accountHex)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
		}
		for iter.Next(true) {
			if iter.Leaf() {
				if !bytes.Equal(iter.Path(), start_accountHex) {
					continue
				}
				path := iter.Path()
				snapshot_accountHexs = append(snapshot_accountHexs, path)
				// 1.convert old node to new proof node
				// 2.update versionListDB
				accountProof := iter.MyLeafProof_gen_path_store(prevBlockTrieDB, blockNumber, 0)
				memory_pool.PutProof(path, blockNumber, accountProof)
				if bytes.Equal(path, end_accountHex) {
					break
				}
			}
		}

		fmt.Printf("Snapshot account number: %d\n", len(snapshot_accountHexs))

		// append to skip list
		for _, accountHex := range snapshot_accountHexs {
			memory_pool.AppendVersionList(accountHex, blockNumber)
		}
	}

	// append delta to newDB, based on write-set of block 1990017
	// update prevBlockTrieDB
	// update versionListDB
	{
		blockNumber := uint64(1990017)

		// write-set
		accountAddrs := store.Fetch_accounts_of_block(oldDB, blockNumber)
		accountHexs := make([][]byte, 0)
		for _, account := range accountAddrs {
			accountHex := trie.AddressToStateHexNibbles(account)
			accountHexs = append(accountHexs, accountHex)
		}

		// append to version list
		for _, accountHex := range accountHexs {
			memory_pool.AppendVersionList(accountHex, blockNumber)
		}

		// state trie
		blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
		selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
		if selected_block == nil {
			test.Fatalf("Failed to read block %d", blockNumber)
		}
		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(oldDB, config)
		t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}
		max_iter_loop := 1000
		tmp_loop_cnt := 0
		for _, accountHex := range accountHexs {
			iter, _ := t.NodeIterator(accountHex)
			for iter.Next(true) {
				tmp_loop_cnt++
				if tmp_loop_cnt > max_iter_loop {
					tmp_loop_cnt = 0
					fmt.Printf("Too many loop\n")
					break
				}

				if iter.Leaf() {
					path := iter.Path()
					if !bytes.Equal(path, accountHex) {
						continue
					}
					// update prevBlockTrieDB
					accountProof := iter.MyLeafProof_gen_path_store(prevBlockTrieDB, blockNumber, 0)
					memory_pool.PutProof(path, blockNumber, accountProof) // append delta to newDB
					break
				}
			}
		}
	}

}

// /usr/local/go/bin/go test -v -timeout 2000s -run ^Test_check_versionlist_size$ myeth/src/store
func Test_v1_11_check_versionlist_size(test *testing.T) {
	// a snapshot, init version list for all account
	// append to versionlist based on write-set

	startBlockNumber := uint64(1990000)
	endBlockNumber := uint64(1991000)

	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/tmp_path_store"
	new_db_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	oldDB, err := rawdb.NewPebbleDBDatabase(chaindata_path, 10240, 2000, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	// delete and create dir_for_path_store
	err = os.RemoveAll(dir_for_path_store)
	if err != nil {
		test.Fatalf("Failed to remove directory %v: %v", dir_for_path_store, err)
	}
	err = os.MkdirAll(dir_for_path_store, os.ModePerm)
	if err != nil {
		test.Fatalf("Failed to create directory %v: %v", dir_for_path_store, err)
	}
	// 检查并创建新数据库目录
	err = os.MkdirAll(new_db_path, os.ModePerm)
	if err != nil {
		test.Fatalf("Failed to create directory %v: %v", new_db_path, err)
	}
	newDB, err := rawdb.NewPebbleDBDatabase(new_db_path, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", new_db_path, err)
	}
	defer newDB.Close()
	err = os.MkdirAll(prev_block_triedb_path, os.ModePerm)
	if err != nil {
		test.Fatalf("Failed to create directory %v: %v", prev_block_triedb_path, err)
	}
	prevBlockTrieDB, err := rawdb.NewPebbleDBDatabase(prev_block_triedb_path, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", prev_block_triedb_path, err)
	}
	defer prevBlockTrieDB.Close()
	err = os.MkdirAll(verionlist_db_path, os.ModePerm)
	if err != nil {
		test.Fatalf("Failed to create directory %v: %v", verionlist_db_path, err)
	}
	versionListDB, err := rawdb.NewPebbleDBDatabase(verionlist_db_path, 10240, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", verionlist_db_path, err)
	}
	defer versionListDB.Close()

	//memory_pool
	memory_pool := store.NewMyMemoryPool(1000000, 1000000, newDB, versionListDB)
	defer memory_pool.Force_Flush()

	// generate a full snapshot at startBlock
	total_version_num := 0
	{
		blockNumber := startBlockNumber
		blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
		selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
		if selected_block == nil {
			test.Fatalf("Failed to read block %d", blockNumber)
		}

		// state trie
		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(oldDB, config)
		t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}

		// iterate leaf nodes
		// 1.convert old node to new proof node
		// 2.update prevBlockTrieDB
		// 3.build versionlist for all nodes
		snapshot_accountHexs := make([][]byte, 2)
		iter, err := t.NodeIterator(nil)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
		}
		for iter.Next(true) {
			if iter.Leaf() {
				path := iter.Path()
				snapshot_accountHexs = append(snapshot_accountHexs, path)
			}
		}

		fmt.Printf("Snapshot account number: %d\n", len(snapshot_accountHexs))
		total_version_num = len(snapshot_accountHexs)

		// append to skip list
		for i, accountHex := range snapshot_accountHexs {
			memory_pool.AppendVersionList(accountHex, blockNumber)
			if i%10000 == 0 {
				fmt.Printf("accumulated %d\n", i)
			}
		}
	}

	// append delta to newDB, based on write-set of new block
	// update versionListDB

	for blockNumber := startBlockNumber + 1; blockNumber < endBlockNumber; blockNumber++ {
		// write-set
		accountAddrs := store.Fetch_accounts_of_block(oldDB, blockNumber)
		accountHexs := make([][]byte, 0)
		for _, account := range accountAddrs {
			accountHex := trie.AddressToStateHexNibbles(account)
			accountHexs = append(accountHexs, accountHex)
		}

		total_version_num += len(accountAddrs)
		if blockNumber%5 == 0 {
			fmt.Printf("block %d, write-set %d, accumulated %d\n", blockNumber, len(accountAddrs), total_version_num)
		}

		// append to version list
		for _, accountHex := range accountHexs {
			memory_pool.AppendVersionList(accountHex, blockNumber)
		}
	}
	fmt.Printf("waiting for flush\n")
	memory_pool.Force_Flush()

}

func Test_v1_12_check_account_state_for_test_13(test *testing.T) {
	account1 := common.HexToAddress("0x7C04d98af1D44DB525491834eFA14121ac7073B1")
	account2 := common.HexToAddress("0x2a65Aca4D5fC5B5C859090a6c34d164135398226")
	startBlockNumber := uint64(1990016)
	endBlockNumber := uint64(1990018)

	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	db, err := rawdb.NewPebbleDBDatabase(chaindata_path, 1024, 2000, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	fmt.Printf("Check account state for account %v\n", account1.Hex())
	if !check_state_leafNode_original_store_pebbeldb(account1, startBlockNumber, endBlockNumber, db, test) {
		test.Fatalf("Failed to check state leaf node for account %v", account1.Hex())
	}
	fmt.Printf("Check account state for account %v\n", account2.Hex())
	if !check_state_leafNode_original_store_pebbeldb(account2, startBlockNumber, endBlockNumber, db, test) {
		test.Fatalf("Failed to check state leaf node for account %v", account2.Hex())
	}
}

// whether parent path must be a prefix of child path
// especially parent is fullnode, child is shortnode
func Test_v1_12_check_trie_path_prefix_for_test_13(test *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	oldDB, err := rawdb.NewPebbleDBDatabase(chaindata_path, 10240, 100, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	blockNumber := uint64(1990018)
	blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
	selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
	if selected_block == nil {
		test.Fatalf("Failed to read block %d", blockNumber)
	}

	acitiveAccountSet := store.Fetch_accounts_of_block(oldDB, blockNumber)
	// sorted account hex
	activeAccountHexs := make([][]byte, 0)
	HexToAccount := make(map[string]common.Address) // reverse map
	for _, account := range acitiveAccountSet {
		accountHex := trie.AddressToStateHexNibbles(account)
		activeAccountHexs = append(activeAccountHexs, accountHex)
		HexToAccount[string(accountHex)] = account
	}
	sort.Slice(activeAccountHexs, func(i, j int) bool { return bytes.Compare(activeAccountHexs[i], activeAccountHexs[j]) < 0 })

	// state trie
	config := triedb.HashDefaults
	triedb := triedb.NewDatabase(oldDB, config)
	t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}

	for _, accountHex := range activeAccountHexs {
		accountKeyBytes := trie.AddressToStateKey(HexToAccount[string(accountHex)])
		iter, err := t.NodeIterator(accountKeyBytes)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
		}
		for iter.Next(true) {
			if !iter.Leaf() {
				continue
			}
			if !bytes.Equal(iter.Path(), accountHex) {
				log.Fatalf("Failed to get leaf node for account %v", HexToAccount[string(accountHex)].Hex())
			}
			// check parent path is prefix of child path
			stack := iter.MyStack()
			for i := 0; i < len(stack)-1; i++ {
				parent := stack[i]
				child := stack[i+1]
				if !bytes.HasPrefix(child.GetPath(), parent.GetPath()) {
					log.Fatalf("Parent path is not prefix of child path\n")
					log.Fatalf("Parent path: %v\n", parent.GetPath())
					log.Fatalf("Child path: %v\n\n", child.GetPath())
				}
			}
			break
		}
	}
}

// 1. read a root-to-leaf path from oldDB, construct a new prooflist
// 2. encode prooflist to bytes, write to kvstore, read, decode bytes to prooflist
// /usr/local/go/bin/go test -v -timeout 100s -run ^Test_proof_to_bytes_encoding_decoding$ myeth/src/store
// func Test_v1_13_proof_to_bytes_encoding_decoding(test *testing.T) {
// 	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
// 	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/tmp2_path_store"
// 	proofdb_path := dir_for_path_store + "/proof_path_store"
// 	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
// 	verionlist_db_path := dir_for_path_store + "/versionlistDB"

// 	oldDB, err := rawdb.NewPebbleDBDatabase(chaindata_path, 10240, 100, "", true, false)
// 	if err != nil {
// 		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
// 	}
// 	defer oldDB.Close()
// 	// delete and create dir_for_path_store
// 	err = os.RemoveAll(dir_for_path_store)
// 	if err != nil {
// 		test.Fatalf("Failed to remove directory %v: %v", dir_for_path_store, err)
// 	}
// 	err = os.MkdirAll(dir_for_path_store, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", dir_for_path_store, err)
// 	}
// 	// 检查并创建新数据库目录
// 	err = os.MkdirAll(proofdb_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", proofdb_path, err)
// 	}
// 	proofDB, err := rawdb.NewPebbleDBDatabase(proofdb_path, 20480, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", proofdb_path, err)
// 	}
// 	defer proofDB.Close()
// 	err = os.MkdirAll(prev_block_triedb_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", prev_block_triedb_path, err)
// 	}
// 	prevBlockTrieDB, err := rawdb.NewPebbleDBDatabase(prev_block_triedb_path, 10240, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", prev_block_triedb_path, err)
// 	}
// 	defer prevBlockTrieDB.Close()
// 	err = os.MkdirAll(verionlist_db_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", verionlist_db_path, err)
// 	}
// 	versionListDB, err := rawdb.NewPebbleDBDatabase(verionlist_db_path, 10240, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", verionlist_db_path, err)
// 	}
// 	defer versionListDB.Close()

// 	//memory_pool
// 	memory_pool := store.NewMyMemoryPool(5000, 5000, proofDB, versionListDB)
// 	// defer memory_pool.Flush()

// 	// construct a prooflist and versionlist for 2 accounts
// 	// 生产proof的逻辑需要修改，单个block 整个变动的 subtree，相关node信息都要一次性更新，而不是一条条path更新
// 	// prevdb, 产生最新的/triednode, proofdb, 整个path存入
// 	// 1.根据acitve account set, 更新versionlist
// 	// 2.根据acitve account set, 产生changed subtree
// 	// 3.更新changed node latest block, 存入prevBlockTrieDB
// 	// 4.得到所有的lastest node blockid之后，更新in-memory prooflist, 将每条path中的node对应到最新的node, 所有node更新自己的blockid以及child blockid:
// 	//		fullnode更新16个child blockid, shortnode更新1个child blockid
// 	// 5. in-memory prooflist存入proofDB
// 	var write_account1_proof [][]trie.MyNode
// 	var write_account2_proof [][]trie.MyNode
// 	{
// 		account1 := common.HexToAddress("0x7C04d98af1D44DB525491834eFA14121ac7073B1")
// 		account1Hex := trie.AddressToStateHexNibbles(account1)
// 		account2 := common.HexToAddress("0x2a65Aca4D5fC5B5C859090a6c34d164135398226")
// 		account2Hex := trie.AddressToStateHexNibbles(account2)
// 		blocks := []uint64{1990016, 1990017, 1990018}
// 		total_leaf_num := 0
// 		for _, blockNumber := range blocks {
// 			blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
// 			selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
// 			if selected_block == nil {
// 				test.Fatalf("Failed to read block %d", blockNumber)
// 			}

// 			changed_paths := store.Gen_for_one_block_delta_with_storageTrie(blockNumber, selected_block, memory_pool, &total_leaf_num, oldDB, prevBlockTrieDB, 0)
// 			if proof1, exists := changed_paths[string(account1Hex)]; exists {
// 				write_account1_proof = append(write_account1_proof, *proof1)
// 			}
// 			if proof2, exists := changed_paths[string(account2Hex)]; exists {
// 				write_account2_proof = append(write_account2_proof, *proof2)
// 			}
// 		}

// 		// store to kvstore
// 		memory_pool.Flush_no_clear_testing()
// 	}

// 	// print paths for write
// 	{
// 		fmt.Printf("account1 write proof\n")
// 		for _, proof := range write_account1_proof {
// 			for i, node := range proof {
// 				fmt.Printf("%d, path: %v, type:%s, ", i, node.GetPath(), trie.GetMyNodeTypeName(node))
// 				switch node.(type) {
// 				case *trie.MyFullNode:
// 					// children pointer
// 					childrenPointer := node.(*trie.MyFullNode).GetChildrenPointer()
// 					fmt.Printf("fullnode children pointer: ")
// 					for i, child := range childrenPointer {
// 						// <i,childnumber, childpath>
// 						fmt.Printf("<%d,%d,%v>,", i, child.BlockNumber, child.Path)
// 					}
// 				case *trie.MyShortNode:
// 					// children pointer
// 					childrenPointer := node.(*trie.MyShortNode).GetChildrenPointer()
// 					fmt.Printf("shortnode children pointer: ")
// 					for i, child := range childrenPointer {
// 						// <i,childnumber, childpath>
// 						fmt.Printf("<%d,%d,%v>,", i, child.BlockNumber, child.Path)
// 					}
// 				}
// 				fmt.Printf("\n")
// 			}
// 			fmt.Printf("\n")
// 		}
// 		fmt.Printf("\n\naccount2 write proof\n")
// 		for _, proof := range write_account2_proof {
// 			for i, node := range proof {
// 				fmt.Printf("%d, path: %v, type:%s, ", i, node.GetPath(), trie.GetMyNodeTypeName(node))
// 				switch node.(type) {
// 				case *trie.MyFullNode:
// 					// children pointer
// 					childrenPointer := node.(*trie.MyFullNode).GetChildrenPointer()
// 					fmt.Printf("fullnode children pointer: ")
// 					for i, child := range childrenPointer {
// 						// <i,childnumber, childpath>
// 						fmt.Printf("<%d,%d,%v>,", i, child.BlockNumber, child.Path)
// 					}
// 				case *trie.MyShortNode:
// 					// children pointer
// 					childrenPointer := node.(*trie.MyShortNode).GetChildrenPointer()
// 					fmt.Printf("shortnode children pointer: ")
// 					for i, child := range childrenPointer {
// 						// <i,childnumber, childpath>
// 						fmt.Printf("<%d,%d,%v>,", i, child.BlockNumber, child.Path)
// 					}
// 				}
// 				fmt.Printf("\n")
// 			}
// 			fmt.Printf("\n")
// 		}
// 		fmt.Printf("\n\n")
// 	}

// 	// read from kvstore, decode to prooflist
// 	// for account1 proof, compare leadnode and lower nodes
// 	// for account2 proof, compare upper nodes with account1 proof
// 	var read_account1_proof [][]trie.MyNode
// 	var read_account2_proof [][]trie.MyNode
// 	{
// 		{ // account1 version: 1990016
// 			account1 := common.HexToAddress("0x7C04d98af1D44DB525491834eFA14121ac7073B1")
// 			versionlist := memory_pool.GetVersionList(trie.AddressToStateHexNibbles(account1))
// 			fmt.Printf("account1 version list: ")
// 			versions := versionlist.ToArray()
// 			for _, version := range versions {
// 				fmt.Printf("%d,", version)
// 			}
// 			fmt.Printf("\n")

// 			// versionlist should filter out unchanged blocks
// 			blocks := []uint64{1990016}
// 			for i, blockNumber := range blocks {
// 				fmt.Printf("compare block %d\n", blockNumber)
// 				read_proof1 := memory_pool.GetProof(trie.AddressToStateHexNibbles(account1), blockNumber)
// 				read_account1_proof = append(read_account1_proof, read_proof1)

// 				// compare proof, compare childpointer is consistent with write
// 				write_proof1 := write_account1_proof[i]
// 				for j, node := range read_proof1 {
// 					if !trie.CompareMyNode(&node, &write_proof1[j]) {
// 						fmt.Printf("different, %d, path: %v, type:%s\n", j, node.GetPath(), trie.GetMyNodeTypeName(node))
// 					}
// 				}

// 				fmt.Printf("\n\n\n")
// 			}
// 		}
// 		{
// 			account2 := common.HexToAddress("0x2a65Aca4D5fC5B5C859090a6c34d164135398226")
// 			versionlist := memory_pool.GetVersionList(trie.AddressToStateHexNibbles(account2))
// 			fmt.Printf("account2 version list: ")
// 			versions := versionlist.ToArray()
// 			for _, version := range versions {
// 				fmt.Printf("%d,", version)
// 			}
// 			fmt.Printf("\n")

// 			blocks := []uint64{1990016, 1990017, 1990018}
// 			for i, blockNumber := range blocks {
// 				fmt.Printf("compare block %d\n", blockNumber)
// 				read_proof2 := memory_pool.GetProof(trie.AddressToStateHexNibbles(account2), blockNumber)
// 				read_account2_proof = append(read_account2_proof, read_proof2)

// 				// compare proof
// 				write_proof2 := write_account2_proof[i]
// 				for j, node := range read_proof2 {
// 					if !trie.CompareMyNode(&node, &write_proof2[j]) {
// 						fmt.Printf("different, %d, path: %v, type:%s\n", j, node.GetPath(), trie.GetMyNodeTypeName(node))
// 					}
// 				}

// 				fmt.Printf("\n\n\n")
// 			}
// 		}
// 		// compare upper nodes of proof1 and proof2 at block 1990017, 1990018
// 		{
// 			for i := 1; i < len(read_account1_proof); i++ {
// 				fmt.Printf("Compare proof at block %d\n", 1990016+i)
// 				proof1 := read_account1_proof[i]
// 				proof2 := read_account2_proof[i]
// 				if len(proof1) != len(proof2) {
// 					test.Fatalf("Different proof length at block %d\n", 1990016+i)
// 				}
// 				// compare each node
// 				for j := 0; j < len(proof1); j++ {

// 				}
// 			}
// 		}
// 	}
// }

// read proof by segment chasing
// 1.generate new prooflist and store in proofdb
// 2.read unchanged account by chasing segment
// func Test_v1_14_search_by_segment_chasing(test *testing.T) {
// 	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
// 	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/tmp2_path_store"
// 	proofdb_path := dir_for_path_store + "/proof_path_store"
// 	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
// 	verionlist_db_path := dir_for_path_store + "/versionlistDB"

// 	oldDB, err := rawdb.NewPebbleDBDatabase(chaindata_path, 10240, 100, "", true, false)
// 	if err != nil {
// 		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
// 	}
// 	defer oldDB.Close()
// 	// delete and create dir_for_path_store
// 	err = os.RemoveAll(dir_for_path_store)
// 	if err != nil {
// 		test.Fatalf("Failed to remove directory %v: %v", dir_for_path_store, err)
// 	}
// 	err = os.MkdirAll(dir_for_path_store, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", dir_for_path_store, err)
// 	}
// 	// 检查并创建新数据库目录
// 	err = os.MkdirAll(proofdb_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", proofdb_path, err)
// 	}
// 	proofDB, err := rawdb.NewPebbleDBDatabase(proofdb_path, 20480, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", proofdb_path, err)
// 	}
// 	defer proofDB.Close()
// 	err = os.MkdirAll(prev_block_triedb_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", prev_block_triedb_path, err)
// 	}
// 	prevBlockTrieDB, err := rawdb.NewPebbleDBDatabase(prev_block_triedb_path, 10240, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", prev_block_triedb_path, err)
// 	}
// 	defer prevBlockTrieDB.Close()
// 	err = os.MkdirAll(verionlist_db_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", verionlist_db_path, err)
// 	}
// 	versionListDB, err := rawdb.NewPebbleDBDatabase(verionlist_db_path, 10240, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", verionlist_db_path, err)
// 	}
// 	defer versionListDB.Close()

// 	//memory_pool
// 	memory_pool := store.NewMyMemoryPool(5000, 5000, proofDB, versionListDB)
// 	// defer memory_pool.Flush()

// 	// construct a prooflist and versionlist for 2 accounts
// 	// 生产proof的逻辑需要修改，单个block 整个变动的 subtree，相关node信息都要一次性更新，而不是一条条path更新
// 	// prevdb, 产生最新的/triednode, proofdb, 整个path存入
// 	// 1.根据acitve account set, 更新versionlist
// 	// 2.根据acitve account set, 产生changed subtree
// 	// 3.更新changed node latest block, 存入prevBlockTrieDB
// 	// 4.得到所有的lastest node blockid之后，更新in-memory prooflist, 将每条path中的node对应到最新的node, 所有node更新自己的blockid以及child blockid:
// 	//		fullnode更新16个child blockid, shortnode更新1个child blockid
// 	// 5. in-memory prooflist存入proofDB

// 	{
// 		blocks := []uint64{1990016, 1990017, 1990018}
// 		total_leaf_num := 0
// 		for _, blockNumber := range blocks {
// 			blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
// 			selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
// 			if selected_block == nil {
// 				test.Fatalf("Failed to read block %d", blockNumber)
// 			}
// 			store.Gen_for_one_block_delta_with_storageTrie(blockNumber, selected_block, memory_pool, &total_leaf_num, oldDB, prevBlockTrieDB, 0)
// 		}

// 		// store to kvstore
// 		memory_pool.Flush_no_clear_testing()
// 	}

// 	// read unchanged account at block 1990018 by segment chasing
// 	// account1 version: 1990016
// 	account1 := common.HexToAddress("0x7C04d98af1D44DB525491834eFA14121ac7073B1")
// 	blockNumber := uint64(1990018)
// 	read_proof := store.Must_read_proof_segment_chasing(account1, blockNumber, oldDB, memory_pool)

// 	// original proof
// 	original_proof := store.Point_query_geth_proof_for_test(account1, blockNumber, oldDB)

// 	// compare
// 	if len(read_proof) != len(original_proof) {
// 		test.Fatalf("Different length of proof for address %v: %d vs %d", account1.Hex(), len(read_proof), len(original_proof))
// 	}
// 	for i := 0; i < len(original_proof); i++ {
// 		want_node_RLPBytes := original_proof[i]
// 		get_node_RLPBytes := read_proof[i]
// 		if !bytes.Equal(want_node_RLPBytes, get_node_RLPBytes) {
// 			fmt.Printf("want node\t: %v\n", want_node_RLPBytes)
// 			fmt.Printf("get node\t: %v\n", get_node_RLPBytes)
// 			fmt.Printf("Different proof for node %d\n", i)
// 		}
// 	}
// }

// /usr/local/go/bin/go test -v -timeout 7200s -run ^Test_15_check_newProofDB_and_originalMerkelProof$ myeth/src/store
// func Test_v1_15_check_newProofDB_and_originalMerkelProof(test *testing.T) {
// 	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
// 	oldDB, err := rawdb.NewPebbleDBDatabase(chaindata_path, 10240, 100, "", true, false)
// 	if err != nil {
// 		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
// 	}
// 	defer oldDB.Close()

// 	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/test15_path_store"
// 	proofdb_path := dir_for_path_store + "/proof_path_store"
// 	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
// 	verionlist_db_path := dir_for_path_store + "/versionlistDB"
// 	// delete and create dir_for_path_store
// 	err = os.RemoveAll(dir_for_path_store)
// 	if err != nil {
// 		test.Fatalf("Failed to remove directory %v: %v", dir_for_path_store, err)
// 	}
// 	err = os.MkdirAll(dir_for_path_store, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", dir_for_path_store, err)
// 	}
// 	// 检查并创建新数据库目录
// 	err = os.MkdirAll(proofdb_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", proofdb_path, err)
// 	}
// 	proofDB, err := rawdb.NewPebbleDBDatabase(proofdb_path, 20480, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", proofdb_path, err)
// 	}
// 	defer proofDB.Close()
// 	err = os.MkdirAll(prev_block_triedb_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", prev_block_triedb_path, err)
// 	}
// 	prevBlockTrieDB, err := rawdb.NewPebbleDBDatabase(prev_block_triedb_path, 10240, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", prev_block_triedb_path, err)
// 	}
// 	defer prevBlockTrieDB.Close()
// 	err = os.MkdirAll(verionlist_db_path, os.ModePerm)
// 	if err != nil {
// 		test.Fatalf("Failed to create directory %v: %v", verionlist_db_path, err)
// 	}
// 	versionListDB, err := rawdb.NewPebbleDBDatabase(verionlist_db_path, 10240, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", verionlist_db_path, err)
// 	}
// 	defer versionListDB.Close()

// 	// for each query: addr, blk
// 	// startBlockNumber := uint64(2000001)
// 	// endBlockNumber := uint64(2000002)
// 	// baseBlockNumber := uint64(2000000)
// 	baseBlockNumber := uint64(1914069)
// 	startBlockNumber := uint64(baseBlockNumber + 1)
// 	endBlockNumber := uint64(baseBlockNumber + 2)

// 	blockNumbers, blockHashes := rawdb.ReadAllCanonicalHashes(oldDB, baseBlockNumber, endBlockNumber+1, int(endBlockNumber-baseBlockNumber+1))
// 	if len(blockNumbers) == 0 {
// 		log.Fatalf("Failed to read block numbers")
// 	}

// 	// generate path-store
// 	memory_pool := store.NewMyMemoryPool(5000, 5000, proofDB, versionListDB)
// 	total_leaf_num := 0

// 	// base block
// 	// baseBlockHash := rawdb.ReadCanonicalHash(oldDB, baseBlockNumber)
// 	baseBlockHash := blockHashes[0]
// 	if baseBlockHash == (common.Hash{}) {
// 		log.Fatalf("Failed to read base block hash")
// 	}
// 	baseBlock := rawdb.ReadBlock(oldDB, baseBlockHash, baseBlockNumber)
// 	if baseBlock == nil {
// 		log.Fatalf("Failed to read base block %v", baseBlockNumber)
// 	}
// 	base_snap_leaf_num := store.Gen_for_base_block(baseBlockNumber, baseBlock,
// 		memory_pool, &total_leaf_num, oldDB, prevBlockTrieDB)
// 	fmt.Printf("Base block %d, leaf node num: %d\n", baseBlockNumber, base_snap_leaf_num)

// 	// iterate delta block
// 	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
// 		blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
// 		selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
// 		if selected_block == nil {
// 			test.Fatalf("Failed to read block %d", blockNumber)
// 		}
// 		store.Gen_for_one_block_delta_with_storageTrie(blockNumber, selected_block, memory_pool, &total_leaf_num, oldDB,
// 			prevBlockTrieDB, baseBlockNumber)
// 	}
// 	memory_pool.Force_Flush() // flag for testing in-memoory and on-disk new proof

// 	// for each block in range
// 	for blockNumber := startBlockNumber; blockNumber <= endBlockNumber; blockNumber++ {
// 		// read from original db
// 		original_proofs := store.Get_block_proof_from_original_store(blockNumber, oldDB)

// 		// compare with path store
// 		for addr, original_proof := range original_proofs {
// 			// log.Printf("Checking address %v\n", addr.Hex())
// 			new_proof := store.Point_read_original_state_proof_wo_decode_path_store(addr, blockNumber, memory_pool)
// 			if len(new_proof) != len(original_proof) {
// 				test.Fatalf("Different length of proof for address %v: %d vs %d", addr.Hex(), len(new_proof), len(original_proof))
// 			}

// 			for i := 0; i < len(original_proof); i++ {
// 				// raw_node_bytes := trie.MyNodeToOriginalProofBytes(original_proof[i])
// 				// if !bytes.Equal(raw_node_bytes, new_proof[i]) {
// 				// 	test.Fatalf("Different proof for address %v, node %d", addr.Hex(), i)
// 				// }
// 				want_node_RLPBytes := original_proof[i]
// 				get_node_RLPBytes := new_proof[i]
// 				if !bytes.Equal(want_node_RLPBytes, get_node_RLPBytes) {
// 					fmt.Printf("want node\t: %v\n", want_node_RLPBytes)
// 					fmt.Printf("get node\t: %v\n", get_node_RLPBytes)
// 					test.Fatalf("Different proof for address %v, node %d\n", addr.Hex(), i)
// 				}
// 			}
// 		}
// 	}
// }

// /usr/local/go/bin/go test -v -timeout 1000s -run ^Test_16_check_block_account_set$ myeth/src/store
func Test_v1_16_check_block_account_set(test *testing.T) {
	// a snapshot, init version list for all account
	// append to versionlist based on write-set

	startBlockNumber := uint64(1920000)
	endBlockNumber := uint64(2000000)
	// startBlockNumber := uint64(1990000)
	// endBlockNumber := uint64(1991000)

	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"

	oldDB, err := rawdb.NewPebbleDBDatabase(chaindata_path, 40960, 2000, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	// generate a full snapshot at startBlock
	total_version_num := 0
	{
		blockNumber := startBlockNumber
		blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
		selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
		if selected_block == nil {
			test.Fatalf("Failed to read block %d", blockNumber)
		}

		// state trie
		config := triedb.HashDefaults
		triedb := triedb.NewDatabase(oldDB, config)
		t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
		if err != nil {
			log.Fatalf("new state trie: %s", err)
		}

		// iterate leaf nodes
		// 1.convert old node to new proof node
		// 2.update prevBlockTrieDB
		// 3.build versionlist for all nodes
		snapshot_accountHexs := make([][]byte, 2)
		iter, err := t.NodeIterator(nil)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
		}
		for iter.Next(true) {
			if iter.Leaf() {
				path := iter.Path()
				snapshot_accountHexs = append(snapshot_accountHexs, path)
			}
		}

		fmt.Printf("Snapshot account number: %d\n", len(snapshot_accountHexs))
		total_version_num = len(snapshot_accountHexs)
	}

	// write-set of new block
	for blockNumber := startBlockNumber + 1; blockNumber < endBlockNumber; blockNumber++ {
		// write-set
		accountAddrs := store.Fetch_accounts_of_block(oldDB, blockNumber)
		accountHexs := make([][]byte, 0)
		for _, account := range accountAddrs {
			accountHex := trie.AddressToStateHexNibbles(account)
			accountHexs = append(accountHexs, accountHex)
		}

		total_version_num += len(accountAddrs)
		if blockNumber%1000 == 0 {
			fmt.Printf("block %d, write-set %d, accumulated %d\n", blockNumber, len(accountAddrs), total_version_num)
		}
	}
	fmt.Printf(" accumulated %d\n", total_version_num)
}

// /usr/local/go/bin/go test -v -timeout 1000s -run ^Test_17_range_query_2m_pebbeldb_path$ myeth/src/store
func Test_v1_17_range_query_2m_pebbeldb_path(test *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/currrent_path_store"
	proofdb_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	query_file := "../../test_hash/random_query_1990000_2000000.txt"
	result_latency_file := "../../test_hash/range_path_1999000_2000000.txt"

	startBlockNum := uint64(1995000)
	endBlockNum := uint64(1996000)

	store.Start_range_state_query_from_path_store_leveldb(chaindata_path,
		proofdb_path, verionlist_db_path, prev_block_triedb_path, query_file, 100, result_latency_file,
		startBlockNum, endBlockNum)
}

func Test_v1_18_read_block(test *testing.T) {
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/chaindata"
	oldDB, err := rawdb.NewPebbleDBDatabase(chaindata_path, 10240, 100, "", true, false)
	if err != nil {
		test.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	startBlockNum := uint64(1995000)
	endBlockNum := uint64(1996000)
	for blockNumber := startBlockNum; blockNumber <= endBlockNum; blockNumber++ {
		blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
		selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
		if selected_block == nil {
			test.Fatalf("Failed to read block %d", blockNumber)
		}
		fmt.Printf("block %d, hash %v\n", blockNumber, blockHash)
	}
}
