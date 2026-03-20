package store

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethdb"
	"github.com/ethereum/go-ethereum/trie"
)

func Start_query_proof_from_subtree_pebbeldb(newDBPath string,
	query_file_path string, output_file_path string) {
	newDB, err := rawdb.NewPebbleDBDatabase(newDBPath, 1024, 2000, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", newDBPath, err)
	}
	defer newDB.Close()

	start_query_proof_from_subtree(newDB, query_file_path, output_file_path)
}
func start_query_proof_from_subtree(newDB ethdb.Database, query_file_path string, output_file_path string) {
	// 打开一个文件来保存每个查询的延迟
	latencyFile, err := os.Create(output_file_path) // create or overwrite if exists
	if err != nil {
		log.Fatalf("Failed to create latency file: %v", err)
	}
	defer latencyFile.Close()

	// 打开文件
	query_file, err := os.Open(query_file_path)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer query_file.Close()

	// 读取文件内容
	var token string
	var addrNum int
	maxNum := 10000
	var addrs []common.Address
	var blockNums []uint64
	for {
		_, err := fmt.Fscanln(query_file, &token)
		if err != nil {
			break
		}
		// token = addr,blocknumber\n
		token = strings.Trim(token, "\n")
		tokens := strings.Split(token, ",")
		if len(tokens) != 2 {
			log.Fatalf("Invalid query: %v", token)
		}
		// 去掉"0x"并将其转换为common.Address
		address := common.HexToAddress(tokens[0])
		addrs = append(addrs, address)
		blockNum, err := strconv.ParseUint(tokens[1], 10, 64)
		if err != nil {
			log.Fatalf("Failed to parse block number: %v", err)
		}
		blockNums = append(blockNums, blockNum)

		// fmt.Printf("Parsed address: %s, block number: %d\n", address.Hex(), blockNum)

		addrNum++
		if addrNum >= maxNum {
			fmt.Printf("Read %d addresses\n", addrNum)
			break
		}
	}

	// blocknum := uint64(700000)

	var totalLatency int64 = 0 // 累计总延迟
	startTime := time.Now()

	for i, addr := range addrs {
		// fmt.Printf("Address: %v\n", addr)
		var accountProof proofList
		tmp_key := crypto.Keccak256(addr.Bytes())
		// fmt.Printf("Parsed address: %s\n", addr.Hex())
		blocknum := blockNums[i]
		singleStartTime := time.Now()
		err := mySubtreeGetProof(tmp_key, &accountProof, newDB, blocknum)
		singleEndTime := time.Now()
		if err != nil {
			log.Fatalf("Failed to get proof: %v", err)
		}

		latency := singleEndTime.Sub(singleStartTime).Microseconds()
		latencyFile.WriteString(fmt.Sprintf("%d,%v\n", i, latency))
		totalLatency += latency

		// for i, value := range accountProof {
		// 	fmt.Printf("i: %v, Value: %v\n", i, value)
		// }
	}

	endTime := time.Now()
	totalQueries := len(addrs)
	duration := endTime.Sub(startTime).Seconds() // 以秒为单位的时间差
	qps := float64(totalQueries) / duration      // 计算QPS
	averageLatency := float64(totalLatency) / float64(totalQueries)

	// 输出结果
	fmt.Printf("Total queries: %d\n", totalQueries)
	fmt.Printf("Total time: %.2f seconds\n", duration)
	fmt.Printf("QPS: %.2f\n", qps)
	fmt.Printf("Average latency: %.2f μs\n", averageLatency)
}

// in: path is the keccak256 hash of the account address
// in: newDB is the database of the subtree
// in: blockNumber is the block number of the account
// out: proofList is the proof of the account
func mySubtreeGetProof(path []byte, proofList *proofList, newDB ethdb.Database, blockNumber uint64) error {
	path = trie.KeybytesToHex(path)
	subtree_id_byte := path[:2]
	subtree_id_int := uint(subtree_id_byte[0])*16 + uint(subtree_id_byte[1])
	subtree_magic_number := SubMNs[subtree_id_int]
	// fmt.Printf("Subtree %d, magic number %d\n", subtree_id_int, subtree_magic_number)

	// read prefix tree
	// key = subtree_magic_number + "_" + blocknum + "_" + "prefix_tree"
	prefix_tree_key := fmt.Sprintf("%d_%d_prefix_tree", subtree_magic_number, blockNumber)
	prefix_tree_key_bytes := []byte(prefix_tree_key)
	// value = value[0] + "_" + value[1] + "_" + value[2]
	// var prefix_tree_value_bytes []byte
	// delimiter_byte := []byte("_")
	// for i := 0; i <= 1; i++ {
	// 	prefix_tree_value_bytes = append(prefix_tree_value_bytes, root_subtree_node_value[i]...)
	// 	prefix_tree_value_bytes = append(prefix_tree_value_bytes, delimiter_byte...)
	// }
	// prefix_tree_value_bytes = append(prefix_tree_value_bytes, root_subtree_node_value[2]...)
	prefix_tree_value_bytes, err := newDB.Get(prefix_tree_key_bytes)
	if err != nil {
		log.Fatalf("Failed to get prefix tree: %v", err)
		return err
	}
	// delimiter_byte := []byte("_")
	proofList.Put(prefix_tree_key_bytes, prefix_tree_value_bytes)

	first_node_key := fmt.Sprintf("%d_%d_first_node", subtree_magic_number, blockNumber)
	first_node_key_bytes := []byte(first_node_key)
	// first_node_value, err := newDB.Get(first_node_key_bytes)
	first_node_path, err := newDB.Get(first_node_key_bytes)
	if err != nil {
		log.Fatalf("Failed to get first node key: %v", err)
		return err
	}
	// fmt.Printf("First node key: %v, path: %v\n", first_node_key, first_node_path)

	// key = subtree_magic_number + "_" + blocknum + "_" + path
	path_str := hex.EncodeToString(first_node_path[:]) // Encode []byte to hex string
	new_key := fmt.Sprintf("%d_%d_%s", subtree_magic_number, blockNumber, path_str)
	new_key_bytes := []byte(new_key)
	enc, err := newDB.Get(new_key_bytes)
	if err != nil {
		log.Fatalf("Failed to get first node: %v", err)
		return err
	}
	proofList.Put(first_node_path, enc)
	tn := trie.OldMustDecodeNodeUnsafe(enc)

	prefix := path[:2]
	key := path[2:]
	for len(key) > 0 && tn != nil {
		switch n := tn.(type) {
		case *trie.OldShortNode: //== leaf node: [path, value]
			if len(key) < len(n.Key) || !bytes.Equal(n.Key, key[:len(n.Key)]) {
				// The trie doesn't contain the key.
				tn = nil
			} else {
				tn = n.Val
				prefix = append(prefix, n.Key...)
				key = key[len(n.Key):]
			}
		case *trie.OldFullNode: //== extension node: 16 children
			tn = n.Children[key[0]]
			prefix = append(prefix, key[0])
			key = key[1:] //== move to next byte of path
		case trie.OldHashNode:
			// The trie doesn't contain the key.
			// key = subtree_magic_number + "_" + blocknum + "_" + path
			path_str := hex.EncodeToString(prefix[:]) // Encode []byte to hex string
			new_key := fmt.Sprintf("%d_%d_%s", subtree_magic_number, blockNumber, path_str)
			new_key_bytes := []byte(new_key)
			enc, err := newDB.Get(new_key_bytes)
			if err != nil {
				log.Fatalf("Failed to get value: %v", err)
				return err
			}
			proofList.Put(prefix, enc)
			tn = trie.OldMustDecodeNodeUnsafe(enc)
		default:
			return fmt.Errorf("unexpected node type: %T", tn)
		}

	}
	return nil
}
