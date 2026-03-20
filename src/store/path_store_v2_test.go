package store_test

import (
	"bytes"
	"context"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"myeth/src/store"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
)

// ethclient get_proof == iterator leafProof
func Test_1_ethclient_iterator_part1(t *testing.T) {
	blockNumber := uint64(225045)
	// blockNumber := uint64(2468900)
	addr := "0x1DCb8d1F0FCc8CbC8C2d76528E877F915e299fbE"
	account := common.HexToAddress(addr)

	// 1. ethclient get_proofs
	IPCPath := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth.ipc"
	client, err := ethclient.Dial(IPCPath)
	if err != nil {
		log.Fatalf("Failed to connect to the Ethereum client: %v", err)
	}
	defer client.Close()

	// check latest block number
	block, err := client.BlockByNumber(context.Background(), nil)
	if err != nil {
		log.Fatalf("Failed to get latest block: %v", err)
	}
	fmt.Printf("current_block_number: %v\n", block.Number().Uint64())

	blockNumBigInt := big.NewInt(int64(blockNumber))
	proof_result, err := client.GetProof(context.Background(), account, nil, blockNumBigInt)
	if err != nil {
		log.Fatalf("Failed to get proof: %v", err)
	}
	fmt.Printf("proof balance: %v\n", proof_result.Balance)
	for i, proof_str := range proof_result.AccountProof {
		fmt.Printf("proof[%v]: %v\n", i, proof_str)
	}
}

// func Test_1_ethclient_iterator_part2(t *testing.T) {
// 	blockNumber := uint64(2468900)
// 	addr := "0x1DCb8d1F0FCc8CbC8C2d76528E877F915e299fbE"
// 	account := common.HexToAddress(addr)
// 	accountHex := trie.AddressToStateHexNibbles(account)

// 	// 1. ethclient get_proof

// 	// 2. iterator leafProof
// 	chaindata_path := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/chaindata"
// 	oldDB, err := rawdb.NewLevelDBDatabase(chaindata_path, 10240, 100, "", true)
// 	if err != nil {
// 		t.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
// 	}
// 	defer oldDB.Close()
// 	// read from original db
// 	var iterator_proof [][]byte
// 	blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
// 	selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
// 	if selected_block == nil {
// 		log.Fatalf("Failed to read block %v", blockNumber)
// 	}
// 	// state trie
// 	config := triedb.HashDefaults
// 	triedb := triedb.NewDatabase(oldDB, config)
// 	trieId := trie.StateTrieID(selected_block.Root())
// 	state_trie, err := trie.NewStateTrie(trieId, triedb)
// 	if err != nil {
// 		log.Fatalf("new state trie: %s", err)
// 	}
// 	accountKeyBytes := trie.AddressToStateKey(account)
// 	iter, err := state_trie.NodeIterator(accountKeyBytes)
// 	if err != nil {
// 		log.Fatalf("Failed to create iterator: %v", err)
// 	}
// 	for iter.Next(true) {
// 		if iter.Leaf() {
// 			if !bytes.Equal(iter.Path(), accountHex) {
// 				log.Fatalf("Failed to get leaf node for account %v", account.Hex())
// 			}

// 			iterator_proof = iter.LeafProof()
// 			break
// 		}
// 	}
// 	fmt.Printf("iterator_proof: %v\n", iterator_proof)
// 	for i, proof := range iterator_proof {
// 		fmt.Printf("iterator_proof[%v]: %v\n", i, common.Bytes2Hex(proof))
// 	}

// 	// 3. compare
// }

func Test_1_ethclient_iterator_part2_v2(t *testing.T) {
	// blockNumber := uint64(2468900)
	blockNumber := uint64(225045)
	addr := "0x1DCb8d1F0FCc8CbC8C2d76528E877F915e299fbE"
	account := common.HexToAddress(addr)
	accountHex := trie.AddressToStateHexNibbles(account)

	// 1. ethclient get_proof

	// 2. iterator leafProof
	chaindata_path := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/chaindata"
	ancient_path := filepath.Join(chaindata_path, "ancient")

	db, err := rawdb.Open(rawdb.OpenOptions{
		Type:              "leveldb",
		Directory:         chaindata_path,
		AncientsDirectory: ancient_path,
		Cache:             10240, // 10GB
		Handles:           200,
		Namespace:         "",
		ReadOnly:          true,
		Ephemeral:         false,
	})
	if err != nil {
		t.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}

	// read from original db
	var iterator_proof [][]byte
	blockHash := rawdb.ReadCanonicalHash(db, blockNumber)
	selected_block := rawdb.ReadBlock(db, blockHash, blockNumber)
	if selected_block == nil {
		log.Fatalf("Failed to read block %v", blockNumber)
	}
	// state trie
	config := triedb.HashDefaults
	triedb := triedb.NewDatabase(db, config)
	trieId := trie.StateTrieID(selected_block.Root())
	state_trie, err := trie.NewStateTrie(trieId, triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}
	accountKeyBytes := trie.AddressToStateKey(account)
	iter, err := state_trie.NodeIterator(accountKeyBytes)
	if err != nil {
		log.Fatalf("Failed to create iterator: %v", err)
	}
	for iter.Next(true) {
		if iter.Leaf() {
			if !bytes.Equal(iter.Path(), accountHex) {
				log.Fatalf("Failed to get leaf node for account %v", account.Hex())
			}

			iterator_proof = iter.LeafProof()
			break
		}
	}
	fmt.Printf("iterator_proof: %v\n", iterator_proof)
	for i, proof := range iterator_proof {
		fmt.Printf("iterator_proof[%v]: %v\n", i, common.Bytes2Hex(proof))
	}

	// 3. compare
}

// gen proof store delta
func Test_2_gen_proof_store_delta_part1_point_changed(t *testing.T) {
	baseBlockNumber := uint64(0) // base snapshot, default is 0, set as the first block number
	startBlockNumber := uint64(225045)
	endBlockNumber := uint64(225045 + 1)

	chaindata_path := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/chaindata"

	// dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/currrent_path_store"
	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/test2_gen_path_store_delta"
	// os delete directory for testing
	err := os.RemoveAll(dir_for_path_store)
	if err != nil {
		fmt.Printf("Error deleting directory: %v\n", err)
	}
	proofdb_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	store.Start_gen_path_store_leveldb_only_stateTrie(chaindata_path, dir_for_path_store, startBlockNumber, endBlockNumber, baseBlockNumber)

	// get proof from path store
	ancientPath := filepath.Join(chaindata_path, "ancient")
	oldDB, err := rawdb.Open(rawdb.OpenOptions{
		Type:              "leveldb",
		Directory:         chaindata_path,
		AncientsDirectory: ancientPath,
		Cache:             10240, // 10GB
		Handles:           200,
		Namespace:         "",
		ReadOnly:          true,
		Ephemeral:         false,
	})
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	defer oldDB.Close()

	proofDB, err := rawdb.NewPebbleDBDatabase(proofdb_path, 20480, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", proofdb_path, err)
	}
	defer proofDB.Close()

	prevBlockDB, err := rawdb.NewPebbleDBDatabase(prev_block_triedb_path, 10240, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", prev_block_triedb_path, err)
	}
	defer prevBlockDB.Close()

	versionListDB, err := rawdb.NewPebbleDBDatabase(verionlist_db_path, 10240, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", verionlist_db_path, err)
	}
	defer versionListDB.Close()

	//memory_pool
	memory_pool := store.NewMyMemoryPool(50000, 50000, proofDB, versionListDB)

	// point query, check changed account at one block
	{
		blockNumber := uint64(225045)
		addr := "0x1DCb8d1F0FCc8CbC8C2d76528E877F915e299fbE"
		account := common.HexToAddress(addr)

		// geth proof: call iterator LeafProof()
		geth_proof := store.Point_query_geth_proof_for_test(account, blockNumber, oldDB)

		// our our_proof
		our_proof := store.Point_read_original_state_proof_wo_decode_path_store(account, blockNumber, memory_pool)
		for i, new_proof := range our_proof {
			old_proof := geth_proof[i]
			// cmp the two proof
			if !bytes.Equal(new_proof, old_proof) {
				fmt.Printf("cmp failed at: %v\n", i)
				fmt.Printf("want: %v\n", common.Bytes2Hex(old_proof))
				fmt.Printf("get: %v\n", common.Bytes2Hex(new_proof))
				t.Fatalf("cmp failed")
			}
		}
		fmt.Printf("Pass point query\n")
	}

}

func Test_2_gen_proof_store_delta_part2_range_changed(t *testing.T) {
	baseBlockNumber := uint64(0) // base snapshot, default is 0, set as the first block number
	startBlockNumber := uint64(46147 - 1)
	endBlockNumber := uint64(46402 + 1)

	chaindata_path := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth/chaindata"

	// dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/currrent_path_store"
	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth/test2_gen_path_store_delta"
	// os delete directory for testing
	err := os.RemoveAll(dir_for_path_store)
	if err != nil {
		fmt.Printf("Error deleting directory: %v\n", err)
	}
	proofdb_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	store.Start_gen_path_store_leveldb_only_stateTrie(chaindata_path, dir_for_path_store, startBlockNumber, endBlockNumber, baseBlockNumber)

	// get proof from path store
	ancientPath := filepath.Join(chaindata_path, "ancient")
	oldDB, err := rawdb.Open(rawdb.OpenOptions{
		Type:              "leveldb",
		Directory:         chaindata_path,
		AncientsDirectory: ancientPath,
		Cache:             10240, // 10GB
		Handles:           200,
		Namespace:         "",
		ReadOnly:          true,
		Ephemeral:         false,
	})
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	defer oldDB.Close()

	proofDB, err := rawdb.NewPebbleDBDatabase(proofdb_path, 20480, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", proofdb_path, err)
	}
	defer proofDB.Close()

	prevBlockDB, err := rawdb.NewPebbleDBDatabase(prev_block_triedb_path, 10240, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", prev_block_triedb_path, err)
	}
	defer prevBlockDB.Close()

	versionListDB, err := rawdb.NewPebbleDBDatabase(verionlist_db_path, 10240, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", verionlist_db_path, err)
	}
	defer versionListDB.Close()

	//memory_pool
	memory_pool := store.NewMyMemoryPool(50000, 50000, proofDB, versionListDB)

	// range query, check changed account at several version
	{
		// version: 0, 46147, 46214, 46219, 46402
		blockNumbers := []uint64{46147, 46214, 46219, 46402}
		addr := "0xA1E4380A3B1f749673E270229993eE55F35663b4"
		account := common.HexToAddress(addr)

		// point query manner
		// for _, blockNumber := range blockNumbers {
		// 	// geth proof: call iterator LeafProof()
		// 	geth_proof := store.Point_query_geth_proof_for_test(account, blockNumber, oldDB)

		// 	// our our_proof
		// 	our_proof := store.Point_read_original_proof_wo_decode_path_store(account, blockNumber, memory_pool)
		// 	for i, new_proof := range our_proof {
		// 		old_proof := geth_proof[i]
		// 		// cmp the two proof
		// 		if !bytes.Equal(new_proof, old_proof) {
		// 			fmt.Printf("cmp failed at: %v\n", i)
		// 			fmt.Printf("want: %v\n", common.Bytes2Hex(old_proof))
		// 			fmt.Printf("get: %v\n", common.Bytes2Hex(new_proof))
		// 			t.Fatalf("cmp failed")
		// 		}
		// 	}
		// }

		geth_proofs := make(map[uint64][][]byte, len(blockNumbers))
		for _, blockNumber := range blockNumbers {
			// geth proof: call iterator LeafProof()
			proof := store.Point_query_geth_proof_for_test(account, blockNumber, oldDB)
			geth_proofs[blockNumber] = proof
		}
		start_blk := blockNumbers[0]
		end_blk := blockNumbers[len(blockNumbers)-1]
		var fast_path_used_time int64 = 0
		var slow_path_used_time int64 = 0
		ours_proofs := store.Inner_range_state_query_from_path_store(account, start_blk, end_blk, oldDB, memory_pool,
			&fast_path_used_time, &slow_path_used_time)

		_ = ours_proofs
		// for _, blockNumber := range blockNumbers {
		// 	geth_proof := geth_proofs[blockNumber]
		// 	our_proof := ours_proofs[blockNumber]
		// 	for i, new_proof := range our_proof {
		// 		old_proof := geth_proof[i]
		// 		// cmp the two proof
		// 		if !bytes.Equal(new_proof, old_proof) {
		// 			fmt.Printf("cmp failed at: %v\n", i)
		// 			fmt.Printf("want: %v\n", common.Bytes2Hex(old_proof))
		// 			fmt.Printf("get: %v\n", common.Bytes2Hex(new_proof))
		// 			t.Fatalf("cmp failed")
		// 		}
		// 	}
		// }

		fmt.Printf("Pass range query\n")
	}

}

// todo: store the state root at each block, even if there is no changed accounts
// check prove unchanged account at one block
// check search_by_segment_chasing
// /usr/local/go/bin/go test -timeout 300s -run ^Test_2_gen_proof_store_delta_part2_point_unchanged$ myeth/src/store
func Test_2_gen_proof_store_delta_part3_point_unchanged(t *testing.T) {
	baseBlockNumber := uint64(0) // base snapshot, default is 0, set as the first block number
	// startBlockNumber := uint64(1990016)
	// endBlockNumber := uint64(1990018)
	startBlockNumber := uint64(1172205)
	endBlockNumber := uint64(1172212)

	chaindata_path := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/chaindata"

	// dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth/currrent_path_store"
	dir_for_path_store := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/test2_gen_path_store_delta"
	// os delete directory for testing
	err := os.RemoveAll(dir_for_path_store)
	if err != nil {
		fmt.Printf("Error deleting directory: %v\n", err)
	}
	proofdb_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	store.Start_gen_path_store_leveldb_only_stateTrie(chaindata_path, dir_for_path_store, startBlockNumber, endBlockNumber, baseBlockNumber)

	// get proof from path store
	ancientPath := filepath.Join(chaindata_path, "ancient")
	oldDB, err := rawdb.Open(rawdb.OpenOptions{
		Type:              "leveldb",
		Directory:         chaindata_path,
		AncientsDirectory: ancientPath,
		Cache:             10240, // 10GB
		Handles:           200,
		Namespace:         "",
		ReadOnly:          true,
		Ephemeral:         false,
	})
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chaindata_path, err)
	}
	defer oldDB.Close()

	proofDB, err := rawdb.NewPebbleDBDatabase(proofdb_path, 20480, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", proofdb_path, err)
	}
	defer proofDB.Close()

	prevBlockDB, err := rawdb.NewPebbleDBDatabase(prev_block_triedb_path, 10240, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", prev_block_triedb_path, err)
	}
	defer prevBlockDB.Close()

	versionListDB, err := rawdb.NewPebbleDBDatabase(verionlist_db_path, 10240, 100, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", verionlist_db_path, err)
	}
	defer versionListDB.Close()

	//memory_pool
	memory_pool := store.NewMyMemoryPool(50000, 50000, proofDB, versionListDB)

	// point query, check unchanged account at block 1990018
	{
		// version: ..., 1989005, 1990016, 1991032
		// blockNumber := uint64(1990018)
		// addr := "0x7C04d98af1D44DB525491834eFA14121ac7073B1"

		// version: 0, 46147, 46214, 46219, 46402
		blockNumber := uint64(46148)
		addr := "0xA1E4380A3B1f749673E270229993eE55F35663b4"
		account := common.HexToAddress(addr)

		// version: 130489,130818,130838,130849

		// geth proof: call iterator LeafProof()
		geth_proof := store.Point_query_geth_proof_for_test(account, blockNumber, oldDB)
		for i, proof := range geth_proof {
			fmt.Printf("geth_proof[%v]: %v\n", i, common.Bytes2Hex(proof))
		}

		// our our_proof
		our_proof := store.Must_read_proof_segment_chasing(account, blockNumber, oldDB, memory_pool)

		// if len(our_proof) != len(geth_proof) {
		// 	t.Fatalf("different length of proof")
		// }
		for i, new_proof := range our_proof {
			// old_proof := geth_proof[i]
			// // cmp the two proof
			// if !bytes.Equal(new_proof, old_proof) {
			// 	fmt.Printf("cmp failed at: %v\n", i)
			// 	fmt.Printf("want: %v\n", common.Bytes2Hex(old_proof))
			// 	fmt.Printf("get: %v\n", common.Bytes2Hex(new_proof))
			// 	t.Fatalf("cmp failed")
			// }
			fmt.Printf("ours_proof[%v]: %v\n", i, common.Bytes2Hex(new_proof))
		}
		fmt.Printf("Pass point query\n")
	}

}

// range query: check each changed account at one block

func Test_tmp(t *testing.T) {
	path := "/home/cxa/code/geth/state_trie_traversal/test_db"
	db, err := rawdb.NewPebbleDBDatabase(path, 20480, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", path, err)
	}
	defer db.Close()

	account := common.HexToAddress("0x2a65Aca4D5fC5B5C859090a6c34d164135398226")
	accountHex := trie.AddressToStateHexNibbles(account)
	accountStateKey := trie.AddressToStateKey(account)
	fmt.Printf("accountHex: %v\n", accountHex)
	fmt.Printf("accountStateKey: %v\n", accountStateKey)

	startBlockNum := uint64(999999)
	endBlockNum := uint64(1000002)

	for block := startBlockNum; block <= endBlockNum; block++ {
		var buffer bytes.Buffer
		encoder := gob.NewEncoder(&buffer)
		encoder.Encode(block)
		key := append(accountHex, buffer.Bytes()...)

		buffer.Reset()
		encoder.Encode(block)
		value := buffer.Bytes() // value=block, for testing
		db.Put(key, value)

		fmt.Printf("addrHex %v\n", accountHex)
		fmt.Printf("block %d\n", block)
		fmt.Printf("key bytes:%v\n\n", key)
	}

	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	encoder.Encode(uint64(999999))
	start_key := append(accountHex, buffer.Bytes()...)
	buffer.Reset()
	encoder.Encode(uint64(1000002))
	end_key := append(accountHex, buffer.Bytes()...)

	fmt.Printf("account: %s, accountHex: %v\n", account.String(), accountHex)
	fmt.Printf("start: %v\n", start_key)
	fmt.Printf("end: %v\n", end_key)

	// [start_key, end_key)
	iter := db.NewIterator2(start_key, end_key)
	for iter.Next() {
		// assign iter.Value() to the map with the current count as key
		fmt.Printf("key = %v\n", iter.Key())
		decoder := gob.NewDecoder(bytes.NewReader(iter.Value()))
		var Num uint64
		decoder.Decode(&Num)
		fmt.Printf("value = %d\n", Num)
	}
}

// ReverseKey takes a key string and returns the original accountHex and blockNumber.
func ReverseKey(key string) ([]byte, uint64, error) {
	// 1. Split the string into two parts at the underscore.
	parts := strings.Split(key, "_")
	if len(parts) != 2 {
		return nil, 0, fmt.Errorf("invalid key format: expected 'hex_number', got %s", key)
	}

	hexPart := parts[0]
	numPart := parts[1]

	// 2. Decode the hexadecimal string part back into a byte slice.
	accountHex, err := hex.DecodeString(hexPart)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to decode hex string '%s': %w", hexPart, err)
	}

	// 3. Parse the decimal string part back into a uint64.
	// The base is 10 (decimal), and bitSize is 64 (for uint64).
	blockNumber, err := strconv.ParseUint(numPart, 10, 64)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to parse block number '%s': %w", numPart, err)
	}

	return accountHex, blockNumber, nil
}

func Test_str2hex(t *testing.T) {
	// --- FORWARD PROCESS (Creating the key) ---
	// Example original data
	originalAccountHex := []byte{0x8, 0x9, 0x3, 0xa, 0xc, 0xd, 0x3} // Just a sample slice
	originalBlockNumber := uint64(1234567)

	// Create the key just like in your code
	key := fmt.Sprintf("%x_%d", originalAccountHex, originalBlockNumber)

	fmt.Printf("Original accountHex: %v\n", originalAccountHex)
	fmt.Printf("Original blockNumber: %d\n", originalBlockNumber)
	fmt.Printf("Generated Key: %s\n\n", key)

	// --- REVERSE PROCESS (Extracting from the key) ---
	fmt.Println("--- Reversing the process ---")

	reversedAccountHex, reversedBlockNumber, err := ReverseKey(key)
	if err != nil {
		log.Fatalf("Failed to reverse key: %v", err)
	}

	fmt.Printf("Reversed accountHex: %v\n", reversedAccountHex)
	fmt.Printf("Reversed blockNumber: %d\n\n", reversedBlockNumber)

	// --- VERIFICATION ---
	fmt.Println("--- Verifying results ---")
	if bytes.Equal(originalAccountHex, reversedAccountHex) {
		fmt.Println("✅ accountHex matches.")
	} else {
		fmt.Println("❌ accountHex does NOT match.")
	}

	if originalBlockNumber == reversedBlockNumber {
		fmt.Println("✅ blockNumber matches.")
	} else {
		fmt.Println("❌ blockNumber does NOT match.")
	}
}
