package store

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"myeth/histogram"
	"myeth/skiplist"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethdb"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
	// "github.com/huandu/skiplist"
)

// global file handler:  contract address
const Contract_address_dir = "/home/cxa/code/geth/state_trie_traversal/test_hash/point_storage_query"

const Contract_address_file = Contract_address_dir + "/contract_address.txt"

var Contract_address_file_handler *os.File

// generating new storage call APi:
// MyNodeToBytes(): call MyFullNode.encode(), MyShortNode.encode(), ...
// MyMustDecodeNodeUnsafe(): call myDecodeShort(), myDecodeFull(), ...
// iter.MyLeafProof_gen_path_store

// solution 1 : change trie.node before geth sync
// solution 2 : extract and transform trie node by replaying blocks
type MyProofNode struct {
	blob        []byte // original node bytes
	blockNumber uint64 // block number
	key         []byte // key of the node, may have been contained in the blob
}

type Statekey struct {
	Account     [20]byte // Use an array, not a slice
	BlockNumber uint64
}
type Storagekey struct {
	Account     [20]byte // Use an array, not a slice
	SlotHex     [32]byte
	BlockNumber uint64
}

// memory pool: map[account] = proof path, skiplists[account]= version list
// path = [node1, node2, ...] of account
// within block: common ancestor nodes
// across blocks: dedup
type MyMemoryPool struct {
	StateProofs         map[Statekey][]trie.MyNode   // accountHex+blocknumber -> proof path
	StorageProofs       map[Storagekey][]trie.MyNode // accountHex+blocknumber -> proof path
	VersionLists        map[string]*VersionList      // address.Hex() -> version list
	ProofDB             ethdb.Database
	VersionListDB       ethdb.Database
	proofCapacity       int
	versionListCapacity int
}

func NewMyMemoryPool(proofCapacity, versionListCapacity int, proofDB ethdb.Database, versionListDB ethdb.Database) *MyMemoryPool {
	return &MyMemoryPool{
		StateProofs:         make(map[Statekey][]trie.MyNode, proofCapacity),
		StorageProofs:       make(map[Storagekey][]trie.MyNode, proofCapacity),
		VersionLists:        make(map[string]*VersionList, versionListCapacity),
		ProofDB:             proofDB,
		VersionListDB:       versionListDB,
		proofCapacity:       proofCapacity,
		versionListCapacity: versionListCapacity,
	}
}

func (mp *MyMemoryPool) PutProof(account common.Address, blockNumber uint64, proof []trie.MyNode) {
	// key = accountHex + blockNumber
	key := Statekey{
		Account:     account,
		BlockNumber: blockNumber,
	}

	if _, exists := mp.StateProofs[key]; exists {
		return
	}
	mp.StateProofs[key] = proof

	if len(mp.StateProofs) > mp.proofCapacity {
		// key: accountHex + blockNumber, value: proofs bytes
		for statekey, proof := range mp.StateProofs {
			var buffer bytes.Buffer
			encoder := gob.NewEncoder(&buffer)
			encoder.Encode(statekey.BlockNumber)

			key_bytes := append(statekey.Account[:], buffer.Bytes()...)
			proofBytes := proofListToBytes(proof)
			mp.ProofDB.Put(key_bytes, proofBytes)
		}
		//clear
		mp.StateProofs = make(map[Statekey][]trie.MyNode, mp.proofCapacity)
	}
}
func (mp *MyMemoryPool) GetProof(account common.Address, blockNumber uint64) []trie.MyNode {
	key := Statekey{
		Account:     account,
		BlockNumber: blockNumber,
	}

	if proof, exists := mp.StateProofs[key]; exists {
		return proof
	}
	// check proofDB
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	encoder.Encode(blockNumber)
	key_bytes := append(key.Account[:], buffer.Bytes()...)

	proofBytes, err := mp.ProofDB.Get(key_bytes)
	if err != nil {
		log.Fatalf("Failed to read proof from proofDB: %v", err)
		return nil
	}
	proof, err := BytesToProofList(proofBytes)
	if err != nil {
		log.Fatalf("Failed to decode proof: %v", err)
	}
	return proof
}

// todo: seperate state and storage db
func (mp *MyMemoryPool) PutStorageSlot(account common.Address, blockNumber uint64, storageKeyBytes []byte, proof []trie.MyNode) {
	// key = accountHex + storageKeyBytes + blockNumber
	var slot32 [32]byte
	copy(slot32[:], storageKeyBytes)
	key := Storagekey{
		Account:     account,
		SlotHex:     slot32,
		BlockNumber: blockNumber,
	}

	if _, exists := mp.StorageProofs[key]; exists {
		return
	}
	mp.StorageProofs[key] = proof

	if len(mp.StorageProofs) > mp.proofCapacity {
		for storagekey, proof := range mp.StorageProofs {
			var buffer bytes.Buffer
			encoder := gob.NewEncoder(&buffer)
			encoder.Encode(storagekey.BlockNumber)

			key_bytes := append(storagekey.Account[:], storagekey.SlotHex[:]...)
			key_bytes = append(key_bytes, buffer.Bytes()...)
			proofBytes := proofListToBytes(proof)
			mp.ProofDB.Put(key_bytes, proofBytes)
		}
		//clear
		mp.StorageProofs = make(map[Storagekey][]trie.MyNode, mp.proofCapacity)
	}
}
func (mp *MyMemoryPool) GetStorageSlot(account common.Address, blockNumber uint64, storageKeyBytes []byte) []trie.MyNode {
	var slot32 [32]byte
	copy(slot32[:], storageKeyBytes)
	key := Storagekey{
		Account:     account,
		SlotHex:     slot32,
		BlockNumber: blockNumber,
	}

	if proof, exists := mp.StorageProofs[key]; exists {
		return proof
	}
	// check proofDB
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	encoder.Encode(key.BlockNumber)

	key_bytes := append(key.Account[:], key.SlotHex[:]...)
	key_bytes = append(key_bytes, buffer.Bytes()...)

	proofBytes, err := mp.ProofDB.Get(key_bytes)
	if err != nil {
		log.Fatalf("Failed to read proof from proofDB: %v", err)
		return nil
	}
	proof, err := BytesToProofList(proofBytes)
	if err != nil {
		log.Fatalf("Failed to decode proof: %v", err)
	}
	return proof
}

func (mp *MyMemoryPool) AppendVersionList(account common.Address, blockNumber uint64) {
	accountHexStr := account.Hex()
	if _, exists := mp.VersionLists[accountHexStr]; !exists { // create new skiplist
		// check VersionListDB
		key := fmt.Sprintf("%s_versions", accountHexStr)
		key_bytes := []byte(key)
		versionListBytes, err := mp.VersionListDB.Get(key_bytes)
		if err != nil { // key not exist
			mp.VersionLists[accountHexStr] = NewVersionList()
		} else {
			versionList, err := DeserializeVersionlist(versionListBytes)
			if err != nil {
				log.Fatalf("Failed to deserialize version list: %v", err)
			}
			mp.VersionLists[accountHexStr] = versionList
		}
	}
	// append to skiplist
	mp.VersionLists[accountHexStr].AddVersion(blockNumber)

	if len(mp.VersionLists) > mp.versionListCapacity {
		// key: accountHex + "_versions", value: skiplist
		for accountHexStr, versionList := range mp.VersionLists {
			key := fmt.Sprintf("%s_versions", accountHexStr)
			keyBytes := []byte(key)
			versionListBytes, err := versionList.Serialize()
			if err != nil {
				log.Fatalf("Failed to serialize version list: %v", err)
			}
			mp.VersionListDB.Put(keyBytes, versionListBytes)
		}
		//clear
		mp.VersionLists = make(map[string]*VersionList, mp.versionListCapacity)
	}
}
func ReadVersionList(account common.Address, versionListDB ethdb.Database) *VersionList {
	accountHexStr := account.Hex()

	key := fmt.Sprintf("%s_versions", accountHexStr)
	key_bytes := []byte(key)
	versionListBytes, err := versionListDB.Get(key_bytes)
	if err != nil {
		log.Fatalf("Failed to read version list for %s from versionListDB: %v", account.Hex(), err)
		return nil
	}
	versionList, err := DeserializeVersionlist(versionListBytes)
	if err != nil {
		log.Fatalf("Failed to deserialize version list: %v", err)
	}
	return versionList
}

func (mp *MyMemoryPool) GetVersionList(account common.Address) *VersionList {
	accountHexStr := account.Hex()
	if versionList, exists := mp.VersionLists[accountHexStr]; exists {
		return versionList
	}
	key := fmt.Sprintf("%s_versions", accountHexStr)
	key_bytes := []byte(key)
	versionListBytes, err := mp.VersionListDB.Get(key_bytes)
	if err != nil {
		log.Printf("Failed to read version list from versionListDB: %v", err)
		return nil
	}
	versionList, err := DeserializeVersionlist(versionListBytes)
	if err != nil {
		log.Printf("Failed to deserialize version list: %v", err)
		return nil
	}
	return versionList
}

func (mp *MyMemoryPool) Force_Flush() {
	// cross_block_dedup()

	// flush all skiplists to disk
	// key: accountHexStr + "_versions", value: skiplist
	total_versionlist := len(mp.VersionLists)
	versionlist_cnt := 0
	for accountHexStr, versionList := range mp.VersionLists {
		key := fmt.Sprintf("%s_versions", accountHexStr)
		key_bytes := []byte(key)
		versionListBytes, err := versionList.Serialize()
		if err != nil {
			log.Fatalf("Failed to serialize version list: %v", err)
		}
		mp.VersionListDB.Put(key_bytes, versionListBytes)

		versionlist_cnt++
		if total_versionlist > 10000 && versionlist_cnt%100 == 0 {
			fmt.Printf("flushing versionlist %d/%d\n", versionlist_cnt, total_versionlist)
		}
	}

	// flush all paths to disk
	// key: accountHex + blockNumber, value: proofs bytes
	total_proof := len(mp.StateProofs)
	proof_cnt := 0
	for statekey, proof := range mp.StateProofs {
		var buffer bytes.Buffer
		encoder := gob.NewEncoder(&buffer)
		encoder.Encode(statekey.BlockNumber)

		key_bytes := append(statekey.Account[:], buffer.Bytes()...)
		proofBytes := proofListToBytes(proof)
		mp.ProofDB.Put(key_bytes, proofBytes)

		proof_cnt++
		if total_proof > 10000 && proof_cnt%100 == 0 {
			fmt.Printf("flushing proof %d/%d\n", proof_cnt, total_proof)
		}
	}

	// flush all storage proofs to disk
	// key: accountHex + storageKeyBytes + blockNumber, value: proofs bytes
	total_storage_proof := len(mp.StorageProofs)
	storage_proof_cnt := 0
	for storagekey, proof := range mp.StorageProofs {
		var buffer bytes.Buffer
		encoder := gob.NewEncoder(&buffer)
		encoder.Encode(storagekey.BlockNumber)

		key_bytes := append(storagekey.Account[:], storagekey.SlotHex[:]...)
		key_bytes = append(key_bytes, buffer.Bytes()...)
		proofBytes := proofListToBytes(proof)
		mp.ProofDB.Put(key_bytes, proofBytes)

		storage_proof_cnt++
		if total_storage_proof > 10000 && storage_proof_cnt%100 == 0 {
			fmt.Printf("flushing storage proof %d/%d\n", storage_proof_cnt, total_storage_proof)
		}
	}

	//clear
	mp.StateProofs = make(map[Statekey][]trie.MyNode, mp.proofCapacity)
	mp.StorageProofs = make(map[Storagekey][]trie.MyNode, mp.proofCapacity)
	mp.VersionLists = make(map[string]*VersionList, mp.versionListCapacity)
}

// ========================================================
// 1.in-memory proofList []trie.MyNode
// 2.on-disk proofBytes []byte
// 3.original merkel proof RLPBytes [][]byte
// 1 -> proofListToBytes() -> 2 -> BytesToProofList() ->1
// 2 -> BytesToOriginalMerkelProof_without_decoding() -> 3
// 1 -> ProofListToOriginalMerkelProof_without_encoding() -> 3
// ========================================================

// wrap old RLP bytes with blockNumber and path
// fullnode and shortnode stores pointer to children, pointer = {childBlocknumber}
// if child is nil, childBlock is set as 0
// nodeType: 1: fullNode, 2: shortNode, 3: hashNode, 4: valueNode
// schema : nodeType + nodeID + (optional) childPointer + RLP bytes
// fullNode schema:
//
//	1.nodeType + 2.blockNumber + 3.pathLen + 4.path +
//	5.childPointer + 6.RLPLen + 7.RLP bytes
//
// shortNode schema:
//
//	1.nodeType + 2.blockNumber + 3.pathLen + 4.path + 5.keyLen + 6.key
//	7.childPointer + 8.RLPLen + 9.RLP bytes
//
// valueNode and hashNode schema:
//
//	1.nodeType + 2.blockNumber + 3.pathLen + 4.path +
//	5.RLPLen + 6.RLP bytes
func encodeProofNode(n trie.MyNode) []byte {
	var (
		NodeTypeBytes     []byte
		blockNumberBytes  []byte
		pathLenBytes      []byte
		pathBytes         []byte
		childPointerBytes []byte
		RLPLenBytes       []byte
		RLPBytes          []byte
		buffer            []byte
		// for short node
		shortKeyLenBytes []byte
		shortKeyBytes    []byte
	)

	// 2. blockNumber
	blockNumberBytes = make([]byte, 8)
	binary.BigEndian.PutUint64(blockNumberBytes, n.GetBlockNumber())
	// 3. pathLen, 4. path,
	pathBytes = n.GetPath() // max len = 65
	pathLen := uint8(len(pathBytes))
	pathLenBytes = []byte{byte(pathLen)}
	// 1.NodeType, 5&6 short node key,
	// 7.childPointer: full node [16]childBlockNumber, short node {childBlockNumber}
	switch n.(type) {
	case *trie.MyFullNode:
		NodeTypeBytes = []byte{1}
		childPointerBytes = make([]byte, 8*16)
		for i, child := range n.(*trie.MyFullNode).ChildrenPointer {
			binary.BigEndian.PutUint64(childPointerBytes[i*8:], child.BlockNumber)
		}
	case *trie.MyShortNode:
		NodeTypeBytes = []byte{2}
		shortKeyBytes = n.(*trie.MyShortNode).NodeID.Path
		shortKeyLenBytes = []byte{uint8(len(shortKeyBytes))}
		childPointerBytes = make([]byte, 8)
		//child blocknumber
		if n.(*trie.MyShortNode).Val != nil {
			binary.BigEndian.PutUint64(childPointerBytes, n.(*trie.MyShortNode).ChildrenPointer.BlockNumber)
		} else {
			binary.BigEndian.PutUint64(childPointerBytes, uint64(0))
		}
		//child path
		childPtah := n.(*trie.MyShortNode).ChildrenPointer.Path
		childPathLen := uint8(len(childPtah))
		childPathLenBytes := []byte{byte(childPathLen)}
		childPointerBytes = append(childPointerBytes, childPathLenBytes...)
		childPointerBytes = append(childPointerBytes, childPtah...)
	case *trie.MyHashNode:
		NodeTypeBytes = []byte{3}
		childPointerBytes = nil
	case *trie.MyValueNode:
		NodeTypeBytes = []byte{4}
		childPointerBytes = nil
	default:
		log.Fatalf("Unknown node type: %T\n", n)
	}

	// 8. RLPLen, 9. RLP bytes
	RLPBytes = trie.MyNodeToOriginalProofBytes(n)
	RLPLenBytes = make([]byte, 4)
	binary.BigEndian.PutUint32(RLPLenBytes, uint32(len(RLPBytes)))

	// Append all fields to the final byte slice
	buffer = append(buffer, NodeTypeBytes...)            //1. NodeType
	buffer = append(buffer, blockNumberBytes...)         //2.blockNumber
	buffer = append(buffer, pathLenBytes...)             //3. pathLen
	buffer = append(buffer, pathBytes...)                //4. path
	if shortKeyBytes != nil && shortKeyLenBytes != nil { //5&6 short node key
		buffer = append(buffer, shortKeyLenBytes...)
		buffer = append(buffer, shortKeyBytes...)
	}
	if childPointerBytes != nil { //7. childPointer
		buffer = append(buffer, childPointerBytes...)
	}
	buffer = append(buffer, RLPLenBytes...) //8. RLPLen
	buffer = append(buffer, RLPBytes...)    //9. RLP bytes

	// check length
	want_len := 1 + 8 + 1 + len(pathBytes) + len(childPointerBytes) + 4 + len(RLPBytes)

	if _, ok := n.(*trie.MyShortNode); ok {
		want_len = 1 + 8 + 1 + len(pathBytes) + 1 + len(shortKeyBytes) + len(childPointerBytes) + 4 + len(RLPBytes)
	}
	// tmp_len := len(NodeTypeBytes) + len(blockNumberBytes) + len(pathLenBytes) + len(pathBytes) + len(shortKeyLenBytes) + len(shortKeyBytes) + len(childPointerBytes) + len(RLPLenBytes) + len(RLPBytes)
	// if want_len != tmp_len {
	// 	fmt.Printf("want_len: %d, tmp_len: %d\n", want_len, tmp_len)
	// }
	if len(buffer) != want_len {
		log.Fatalf("Failed to serialize node, size: %d, expected: %d\n", len(buffer), want_len)
	}
	return buffer
}

//	type MyWrapFullnode struct{
//		NodeID          MyNodeID
//		ChildrenPointer [16]MyNodeID
//		RLPBytes []byte
//	}
//
// todo: wrap old node, {nodeID, childPointer, RLPBytes}
func decodeProofNode(data []byte) (trie.MyNode, error) {
	offset := 0

	//1.nodeType
	nodeType := data[offset]
	offset += 1
	//2.blockNumber
	if offset+8 > len(data) {
		return nil, fmt.Errorf("invalid data length for blockNumber")
	}
	blockNumber := binary.BigEndian.Uint64(data[offset : offset+8])
	offset += 8
	//3.pathLen, 4.path
	pathLen := int(data[offset])
	offset += 1
	if offset+pathLen > len(data) {
		return nil, fmt.Errorf("invalid data length for path")
	}
	path := data[offset : offset+pathLen]
	offset += pathLen
	//5&6 short node key, 7.childPointer
	var node trie.MyNode
	switch nodeType {
	case 1: // fullNode
		childPointer := [16]trie.MyNodeID{}
		for i := 0; i < 16; i++ {
			if offset+8 > len(data) {
				return nil, fmt.Errorf("invalid data length for child pointer")
			}
			childPointer[i].Path = append(path, byte(i))
			childPointer[i].BlockNumber = binary.BigEndian.Uint64(data[offset : offset+8])
			offset += 8
		}
		nodeId := trie.MyNodeID{Path: path, BlockNumber: blockNumber}
		node = &trie.MyFullNode{
			NodeID:          nodeId,
			ChildrenPointer: childPointer,
		}
	case 2: // shortNode
		// short node key
		shortKeyLen := int(data[offset])
		offset += 1
		if offset+shortKeyLen > len(data) {
			return nil, fmt.Errorf("invalid data length for shortKey")
		}
		shortKey := data[offset : offset+shortKeyLen]
		offset += shortKeyLen
		// childPointer
		if offset+8 > len(data) {
			return nil, fmt.Errorf("invalid data length for shortNode child pointer")
		}
		childBlocknumber := binary.BigEndian.Uint64(data[offset : offset+8])
		offset += 8
		childPathLen := int(data[offset])
		offset += 1
		if offset+childPathLen > len(data) {
			return nil, fmt.Errorf("invalid data length for shortNode child path")
		}
		childPath := data[offset : offset+childPathLen]
		offset += childPathLen
		childPointer := trie.MyNodeID{Path: childPath, BlockNumber: childBlocknumber}
		nodeId := trie.MyNodeID{Path: path, BlockNumber: blockNumber}
		node = &trie.MyShortNode{
			NodeID:          nodeId,
			ChildrenPointer: childPointer,
			Key:             shortKey,
		}
	case 3: // hashNode
		nodeId := trie.MyNodeID{Path: path, BlockNumber: blockNumber}
		node = &trie.MyHashNode{
			NodeID: nodeId,
			Hash:   nil,
		}
	case 4: // valueNode
		nodeId := trie.MyNodeID{Path: path, BlockNumber: blockNumber}
		node = &trie.MyValueNode{
			NodeID: nodeId,
			Value:  nil, //todo: how to parse RLP bytes
		}
	}
	// 8. RLPLen, 9. RLP bytes
	if offset+4 > len(data) {
		return nil, fmt.Errorf("invalid data length for RLP length")
	}
	rlpLen := binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4

	if offset+int(rlpLen) > len(data) {
		return nil, fmt.Errorf("invalid data length for RLP bytes")
	}
	RLPBytes := data[offset : offset+int(rlpLen)]
	//todo: how to parse RLP bytes
	// deep copy
	switch node.(type) {
	case *trie.MyValueNode:
		node.(*trie.MyValueNode).SetRLPBytes(RLPBytes)
	case *trie.MyHashNode:
		log.Fatalf("hashNode should not have RLPBytes")
	case *trie.MyShortNode:
		node.(*trie.MyShortNode).SetRLPBytes(RLPBytes)
	case *trie.MyFullNode:
		node.(*trie.MyFullNode).SetRLPBytes(RLPBytes)
	}

	return node, nil
}

func extract_RLPBytes_without_decoding_from_ProofNodeBytes(data []byte) ([]byte, error) {
	offset := 0

	//1.nodeType
	nodeType := data[offset]
	offset += 1
	//2.blockNumber
	if offset+8 > len(data) {
		return nil, fmt.Errorf("invalid data length for blockNumber")
	}
	// blockNumber := binary.BigEndian.Uint64(data[offset : offset+8])
	offset += 8
	//3.pathLen, 4.path
	pathLen := int(data[offset])
	offset += 1
	if offset+pathLen > len(data) {
		return nil, fmt.Errorf("invalid data length for path")
	}
	// path := data[offset : offset+pathLen]
	offset += pathLen
	//5&6 short node key, 7.childPointer
	// var node trie.MyNode
	switch nodeType {
	case 1: // fullNode
		// childPointer := [16]trie.MyNodeID{}
		for i := 0; i < 16; i++ {
			if offset+8 > len(data) {
				return nil, fmt.Errorf("invalid data length for child pointer")
			}
			// childPointer[i].Path = append(path, byte(i))
			// childPointer[i].BlockNumber = binary.BigEndian.Uint64(data[offset : offset+8])
			offset += 8
		}
		// nodeId := trie.MyNodeID{Path: path, BlockNumber: blockNumber}
		// node = &trie.MyFullNode{
		// 	NodeID:          nodeId,
		// 	ChildrenPointer: childPointer,
		// }
	case 2: // shortNode
		// short node key
		shortKeyLen := int(data[offset])
		offset += 1
		if offset+shortKeyLen > len(data) {
			return nil, fmt.Errorf("invalid data length for shortKey")
		}
		// shortKey := data[offset : offset+shortKeyLen]
		offset += shortKeyLen
		// childPointer
		if offset+8 > len(data) {
			return nil, fmt.Errorf("invalid data length for shortNode child pointer")
		}
		// childBlocknumber := binary.BigEndian.Uint64(data[offset : offset+8])
		offset += 8
		childPathLen := int(data[offset])
		offset += 1
		if offset+childPathLen > len(data) {
			return nil, fmt.Errorf("invalid data length for shortNode child path")
		}
		// childPath := data[offset : offset+childPathLen]
		offset += childPathLen
		// childPointer := trie.MyNodeID{Path: childPath, BlockNumber: childBlocknumber}
		// nodeId := trie.MyNodeID{Path: path, BlockNumber: blockNumber}
		// node = &trie.MyShortNode{
		// 	NodeID:          nodeId,
		// 	ChildrenPointer: childPointer,
		// 	Key:             shortKey,
		// }
		// case 3: // hashNode
		// nodeId := trie.MyNodeID{Path: path, BlockNumber: blockNumber}
		// node = &trie.MyHashNode{
		// 	NodeID: nodeId,
		// 	Hash:   nil,
		// }
		// case 4: // valueNode
		// nodeId := trie.MyNodeID{Path: path, BlockNumber: blockNumber}
		// node = &trie.MyValueNode{
		// 	NodeID: nodeId,
		// 	Value:  nil, //todo: how to parse RLP bytes
		// }
	}
	// 8. RLPLen, 9. RLP bytes
	if offset+4 > len(data) {
		return nil, fmt.Errorf("invalid data length for RLP length")
	}
	rlpLen := binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4

	if offset+int(rlpLen) > len(data) {
		return nil, fmt.Errorf("invalid data length for RLP bytes")
	}
	RLPBytes := data[offset : offset+int(rlpLen)]

	return RLPBytes, nil
}

func extract_RLPBytes_without_encoding_from_ProofNode(n trie.MyNode) []byte {
	return trie.MyNodeToOriginalProofBytes(n)
}

// donot change old RLP bytes,
// wrap it with blockNumber and path manually
// convert proof to bytes
// schema: nodeNum + {len, node bytes} of each node
func proofListToBytes(proof []trie.MyNode) []byte {
	// todo : optimize, seperate each node, decode node only when needed
	serialized_nodes := make([][]byte, len(proof))
	totalSize := 0
	// serialize each node
	for i, node := range proof {
		serialized_nodes[i] = encodeProofNode(node)
		totalSize += len(serialized_nodes[i])
	}

	var buffer []byte
	proofLen := []byte{byte(len(proof))} // max node count=65
	buffer = append(buffer, proofLen...)
	// Append the total size and the serialized nodes to the final byte slice
	for i := 0; i < len(serialized_nodes); i++ {
		nodeLen := uint32(len(serialized_nodes[i]))
		nodeLenBytes := make([]byte, 4)
		binary.BigEndian.PutUint32(nodeLenBytes, nodeLen)
		buffer = append(buffer, nodeLenBytes...)
		buffer = append(buffer, serialized_nodes[i]...)
	}

	return buffer
}

// convert bytes to proof by decoding each node
func BytesToProofList(data []byte) ([]trie.MyNode, error) {
	var proof []trie.MyNode
	offset := 0

	nodeCount := int(data[offset])
	offset += 1

	for i := 0; i < nodeCount; i++ {
		if offset+4 > len(data) {
			return nil, fmt.Errorf("invalid data length for node length")
		}
		nodeLen := binary.BigEndian.Uint32(data[offset : offset+4])
		offset += 4

		if offset+int(nodeLen) > len(data) {
			return nil, fmt.Errorf("invalid data length for node bytes")
		}
		nodeBytes := data[offset : offset+int(nodeLen)]
		offset += int(nodeLen)

		// parse this node
		node, err := decodeProofNode(nodeBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse node %d: %w", i, err)
		}
		proof = append(proof, node)
	}

	return proof, nil
}

func BytesToOriginalMerkelProof_without_decoding(data []byte) ([][]byte, error) {
	var original_proof [][]byte
	offset := 0

	nodeCount := int(data[offset])
	offset += 1

	//exclude leaf node
	for i := 0; i < nodeCount-1; i++ {
		if offset+4 > len(data) {
			return nil, fmt.Errorf("invalid data length for node length")
		}
		nodeLen := binary.BigEndian.Uint32(data[offset : offset+4])
		offset += 4

		if offset+int(nodeLen) > len(data) {
			return nil, fmt.Errorf("invalid data length for node bytes")
		}
		nodeBytes := data[offset : offset+int(nodeLen)]
		offset += int(nodeLen)

		node_RLPBytes, _ := extract_RLPBytes_without_decoding_from_ProofNodeBytes(nodeBytes)
		original_proof = append(original_proof, node_RLPBytes)
	}

	return original_proof, nil
}
func ProofListToOriginalMerkelProof_without_encoding(proof []trie.MyNode) ([][]byte, error) {
	var original_proof [][]byte
	// exclude leafnode
	for _, node := range proof[:len(proof)-1] {
		node_RLPBytes := extract_RLPBytes_without_encoding_from_ProofNode(node)
		original_proof = append(original_proof, node_RLPBytes)
	}
	return original_proof, nil
}

type MyUndecProofNode struct {
	blockNumber uint64
	path        []byte
	bytes       []byte // original node bytes
}

func bytesToProofNodeWithoutDec(data []byte) []MyUndecProofNode {
	var proofNodes []MyUndecProofNode
	offset := 0

	for offset < len(data) {
		// schema: blockNumber + pathLen + path + nodeLen + node bytes

		// read blockNumber 8 byte
		blockNumber := binary.BigEndian.Uint64(data[offset : offset+8])
		offset += 8 // Move past the blockNumber field
		// read pathLen 4 byte
		pathLen := binary.BigEndian.Uint32(data[offset : offset+4])
		offset += 4 // Move past the pathLen field
		// read path with pathLen bytes
		path := data[offset : offset+int(pathLen)]
		offset += int(pathLen) // Move past the path field
		// read nodeLen 4 byte
		nodeLen := binary.BigEndian.Uint32(data[offset : offset+4])
		offset += 4 // Move past the nodeLen field
		// read node with nodeLen bytes
		nodeBytes := data[offset : offset+int(nodeLen)]
		offset += int(nodeLen) // Move the offset by the size of the node

		// donot convert bytes to original node

		// Add the node to the proof list
		proofNodes = append(proofNodes, MyUndecProofNode{blockNumber, path, nodeBytes})
	}

	return proofNodes
}

func bytesToProofBytesWithoutDec(data []byte) [][]byte {
	var proofBytes [][]byte
	offset := 0

	for offset < len(data) {
		// schema: blockNumber + pathLen + path + nodeLen + node bytes

		// read blockNumber 8 byte
		_ = binary.BigEndian.Uint64(data[offset : offset+8])
		offset += 8 // Move past the blockNumber field
		// read pathLen 4 byte
		pathLen := binary.BigEndian.Uint32(data[offset : offset+4])
		offset += 4 // Move past the pathLen field
		// read path with pathLen bytes
		_ = data[offset : offset+int(pathLen)]
		offset += int(pathLen) // Move past the path field
		// read nodeLen 4 byte
		nodeLen := binary.BigEndian.Uint32(data[offset : offset+4])
		offset += 4 // Move past the nodeLen field
		// read node with nodeLen bytes
		nodeBytes := data[offset : offset+int(nodeLen)]
		offset += int(nodeLen) // Move the offset by the size of the node

		// donot convert bytes to node

		// Add the node to the proof list
		proofBytes = append(proofBytes, nodeBytes)
	}

	return proofBytes
}

func skiplistToBytes(skiplist *skiplist.SkipList) []byte {
	var buffer bytes.Buffer

	// Iterate over the skiplist and convert each block number (uint64) to bytes
	elem := skiplist.Front()
	for elem != nil {
		blockNumber := elem.Key().(uint64)
		// Serialize blockNumber (uint64) to 8-byte slice
		if err := binary.Write(&buffer, binary.BigEndian, blockNumber); err != nil {
			panic("Failed to write uint64 to buffer")
		}
		elem = elem.Next()
	}

	// Return the concatenated byte slice
	return buffer.Bytes()
}

func BytesToSkiplist(data []byte) *skiplist.SkipList {
	skiplist := skiplist.New(skiplist.Uint64)
	buffer := bytes.NewReader(data)

	for {
		var blockNumber uint64
		// Read the next 8 bytes and convert them into a uint64
		err := binary.Read(buffer, binary.BigEndian, &blockNumber)
		if err != nil {
			break // Stop reading when there are no more bytes to read
		}

		// value: nil or prev version leaf node
		skiplist.Set(blockNumber, nil)
	}

	return skiplist
}

// func (mp *MemoryPool) cross_block_dedup()
// {
// 	for addr, proof := range mp.Proofs {
// 		// dedup
// 	}
// }

func Fetch_accounts_of_block(oldDB ethdb.Database, blockNumber uint64) []common.Address {
	blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
	selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
	if selected_block == nil {
		log.Fatalf("Failed to read block %v", blockNumber)
	}

	// iterate transactions and accounts
	accountSet := make(map[common.Address]bool)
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
	// set to list
	accountList := make([]common.Address, 0)
	for addr, _ := range accountSet {
		accountList = append(accountList, addr)
	}
	return accountList
}

func fetch_accounts_for_selected_block(oldDB ethdb.Database, selected_block *types.Block, blockNumber uint64) []common.Address {
	if selected_block == nil {
		log.Fatalf("selected_block is nil")
	}

	// iterate transactions and accounts
	accountSet := make(map[common.Address]bool)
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
	// set to list
	accountList := make([]common.Address, 0)
	for addr, _ := range accountSet {
		accountList = append(accountList, addr)
	}
	return accountList
}

type GenPathStore_Metrics struct {
	// TotalLeafNodeNum                int
	TotalAccountNum                 int // EOA + Contract
	TotalContractNum                int
	StorageSlotNum_of_all_Contracts int
	AvgStorageSlotNum_of_Contracts  float64 // StorageSlotNum_of_all_Contracts / TotalContractNum
}

// [startBlockNumber, endBlockNumber]
// convert original trie node to MyProofNode
// original node [db] -> node+blockNumber [prevBlockDB] -> MyProofPath [proofDB]
// prevBlockDB: add blockNumber to each original node, key=path, value=prev block
func Start_gen_path_store_only_stateTrie(oldDB ethdb.Database,
	stateTrie_proofDB ethdb.Database, stateTrie_prevBlockDB ethdb.Database, stateTrie_versionListDB ethdb.Database,
	startBlockNumber uint64, endBlockNumber uint64, baseBlockNumber uint64) {

	// check latest block number
	latestBlockNumber := rawdb.ReadHeaderNumber(oldDB, rawdb.ReadHeadBlockHash(oldDB))
	if latestBlockNumber == nil {
		log.Fatalf("Failed to read the latest block number")
		return
	}
	fmt.Printf("Latest block number: %d\n", *latestBlockNumber)
	log.Printf("Latest block number: %d\n", *latestBlockNumber)
	// check endBlockNumber
	if endBlockNumber > *latestBlockNumber {
		endBlockNumber = *latestBlockNumber
	}

	// iterate blocks

	//stateTrie_memory_pool
	stateTrie_memory_pool := NewMyMemoryPool(100000, 100000, stateTrie_proofDB, stateTrie_versionListDB)

	metrics := GenPathStore_Metrics{}

	// create a snapshot as a base, to avoid searching non-existing nodes
	// baseBlockHash := rawdb.ReadCanonicalHash(oldDB, baseBlockNumber)
	// if baseBlockHash == (common.Hash{}) {
	// 	log.Fatalf("Failed to read base block hash")
	// }
	// baseBlock := rawdb.ReadBlock(oldDB, baseBlockHash, baseBlockNumber)
	// if baseBlock == nil {
	// 	log.Fatalf("Failed to read base block %v", baseBlockNumber)
	// }
	// base_snap_leaf_num := Gen_for_base_block(baseBlockNumber, baseBlock,
	// 	memory_pool, &total_leaf_node_num, oldDB, prevBlockDB)
	// skip base block
	// if baseBlockNumber == startBlockNumber {
	// 	startBlockNumber += 1
	// }
	// fmt.Printf("Base block %d, leaf node num: %d\n", baseBlockNumber, base_snap_leaf_num)

	// iterate blocks
	// ==todo, query block from column store instead of rawdb
	for i := startBlockNumber; i <= endBlockNumber; i++ {
		blockHash := rawdb.ReadCanonicalHash(oldDB, i)
		selected_block := rawdb.ReadBlock(oldDB, blockHash, i)
		if selected_block == nil {
			log.Fatalf("Failed to read block %v", i)
		}

		Gen_for_one_block_delta_only_stateTrie(i, selected_block, oldDB,
			stateTrie_memory_pool, stateTrie_prevBlockDB,
			baseBlockNumber, &metrics)
	}

	metrics.TotalAccountNum += len(stateTrie_memory_pool.StateProofs)
	stateTrie_memory_pool.Force_Flush()

	fmt.Printf("total account num: %d\n", metrics.TotalAccountNum)
	log.Printf("total account num: %d\n", metrics.TotalAccountNum)
}

func Start_gen_path_store_with_storageTrie(oldDB ethdb.Database,
	stateTrie_proofDB ethdb.Database, stateTrie_prevBlockDB ethdb.Database, stateTrie_versionListDB ethdb.Database,
	storageTrie_proofDB ethdb.Database, storageTrie_prevBlockDB ethdb.Database, storageTrie_versionListDB ethdb.Database,
	startBlockNumber uint64, endBlockNumber uint64, baseBlockNumber uint64) {

	// check latest block number
	latestBlockNumber := rawdb.ReadHeaderNumber(oldDB, rawdb.ReadHeadBlockHash(oldDB))
	if latestBlockNumber == nil {
		log.Fatalf("Failed to read the latest block number")
		return
	}
	fmt.Printf("Latest block number: %d\n", *latestBlockNumber)
	log.Printf("Latest block number: %d\n", *latestBlockNumber)
	// check endBlockNumber
	if endBlockNumber > *latestBlockNumber {
		endBlockNumber = *latestBlockNumber
	}

	// iterate blocks

	//stateTrie_memory_pool
	stateTrie_memory_pool := NewMyMemoryPool(100000, 100000, stateTrie_proofDB, stateTrie_versionListDB)
	//storageTrie_memory_pool
	storageTrie_memory_pool := NewMyMemoryPool(100000, 100000, storageTrie_proofDB, storageTrie_versionListDB)

	metrics := GenPathStore_Metrics{}

	// create a snapshot as a base, to avoid searching non-existing nodes
	// baseBlockHash := rawdb.ReadCanonicalHash(oldDB, baseBlockNumber)
	// if baseBlockHash == (common.Hash{}) {
	// 	log.Fatalf("Failed to read base block hash")
	// }
	// baseBlock := rawdb.ReadBlock(oldDB, baseBlockHash, baseBlockNumber)
	// if baseBlock == nil {
	// 	log.Fatalf("Failed to read base block %v", baseBlockNumber)
	// }
	// base_snap_leaf_num := Gen_for_base_block(baseBlockNumber, baseBlock,
	// 	memory_pool, &total_leaf_node_num, oldDB, prevBlockDB)
	// skip base block
	// if baseBlockNumber == startBlockNumber {
	// 	startBlockNumber += 1
	// }
	// fmt.Printf("Base block %d, leaf node num: %d\n", baseBlockNumber, base_snap_leaf_num)

	// iterate blocks
	// ==todo, query block from column store instead of rawdb
	for i := startBlockNumber; i <= endBlockNumber; i++ {
		blockHash := rawdb.ReadCanonicalHash(oldDB, i)
		selected_block := rawdb.ReadBlock(oldDB, blockHash, i)
		if selected_block == nil {
			log.Fatalf("Failed to read block %v", i)
		}

		// Gen_for_one_block_delta_with_storageTrie(i, selected_block, oldDB,
		// 	stateTrie_memory_pool, stateTrie_prevBlockDB,
		// 	storageTrie_memory_pool, storageTrie_prevBlockDB,
		// 	baseBlockNumber, &metrics)
	}

	metrics.TotalAccountNum += len(stateTrie_memory_pool.StateProofs)
	stateTrie_memory_pool.Force_Flush()
	storageTrie_memory_pool.Force_Flush()

	metrics.AvgStorageSlotNum_of_Contracts = float64(metrics.StorageSlotNum_of_all_Contracts) / float64(metrics.TotalContractNum)
	contract_portion := float64(metrics.TotalContractNum) / float64(metrics.TotalAccountNum)

	fmt.Printf("total account num: %d, contract num: %d (%.2f%%), total slot num %d, avg slot num %.2f \n", metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion*100, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
	log.Printf("total account num: %d, contract num: %d (%.2f%%), total slot num %d, avg slot num %.2f \n", metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion*100, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
}

// storageFlag: 0, only stateTrie; 1, only storageTrie; 2, both stateTrie and storageTrie
func Start_gen_path_store(oldDB ethdb.Database,
	stateTrie_proofDB ethdb.Database, stateTrie_prevBlockDB ethdb.Database, stateTrie_versionListDB ethdb.Database,
	storageTrie_proofDB ethdb.Database, storageTrie_prevBlockDB ethdb.Database, storageTrie_versionListDB ethdb.Database,
	startBlockNumber uint64, endBlockNumber uint64, baseBlockNumber uint64,
	storageFlag int) {

	// check latest block number
	latestBlockNumber := rawdb.ReadHeaderNumber(oldDB, rawdb.ReadHeadBlockHash(oldDB))
	if latestBlockNumber == nil {
		log.Fatalf("Failed to read the latest block number")
		return
	}
	fmt.Printf("Latest block number: %d\n", *latestBlockNumber)
	log.Printf("Latest block number: %d\n", *latestBlockNumber)
	// check endBlockNumber
	if endBlockNumber > *latestBlockNumber {
		endBlockNumber = *latestBlockNumber
	}

	// iterate blocks

	//stateTrie_memory_pool
	stateTrie_memory_pool := NewMyMemoryPool(100000, 100000, stateTrie_proofDB, stateTrie_versionListDB)
	//storageTrie_memory_pool
	storageTrie_memory_pool := NewMyMemoryPool(100000, 100000, storageTrie_proofDB, storageTrie_versionListDB)

	metrics := GenPathStore_Metrics{}

	// create a snapshot as a base, to avoid searching non-existing nodes

	// iterate blocks
	// ==todo, query block from column store instead of rawdb
	for i := startBlockNumber; i <= endBlockNumber; i++ {
		blockHash := rawdb.ReadCanonicalHash(oldDB, i)
		selected_block := rawdb.ReadBlock(oldDB, blockHash, i)
		if selected_block == nil {
			log.Fatalf("Failed to read block %v", i)
		}

		switch storageFlag {
		case 0:
			Gen_for_one_block_delta_only_stateTrie(i, selected_block, oldDB,
				stateTrie_memory_pool, stateTrie_prevBlockDB,
				baseBlockNumber, &metrics)
		// case 1:
		// 	Gen_for_one_block_delta_only_storageTrie(i, selected_block, oldDB,
		// 		stateTrie_memory_pool, stateTrie_prevBlockDB,
		// 		storageTrie_memory_pool, storageTrie_prevBlockDB,
		// 		baseBlockNumber, &metrics)
		// case 2:
		// 	Gen_for_one_block_delta_with_storageTrie(i, selected_block, oldDB,
		// 		stateTrie_memory_pool, stateTrie_prevBlockDB,
		// 		storageTrie_memory_pool, storageTrie_prevBlockDB,
		// 		baseBlockNumber, &metrics)
		default:
			log.Fatalf("Invalid storageFlag: %d", storageFlag)
		}
	}

	metrics.TotalAccountNum += len(stateTrie_memory_pool.StateProofs)
	stateTrie_memory_pool.Force_Flush()
	storageTrie_memory_pool.Force_Flush()

	if metrics.TotalContractNum > 0 {
		metrics.AvgStorageSlotNum_of_Contracts = float64(metrics.StorageSlotNum_of_all_Contracts) / float64(metrics.TotalContractNum)
	} else {
		metrics.AvgStorageSlotNum_of_Contracts = 0
	}
	contract_portion := float64(0)
	if metrics.TotalAccountNum > 0 {
		contract_portion = float64(metrics.TotalContractNum) / float64(metrics.TotalAccountNum)
	}
	fmt.Printf("total account num: %d, contract num: %d (%.2f%%), total slot num %d, avg slot num %.2f \n", metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion*100, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
	log.Printf("total account num: %d, contract num: %d (%.2f%%), total slot num %d, avg slot num %.2f \n", metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion*100, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
}

// todo: write base block
// return: existing leaf node num
// func Gen_for_base_block(baseBlockNumber uint64, selected_block *types.Block,
// 	memory_pool *MyMemoryPool, total_leaf_node_num *int,
// 	oldDB ethdb.Database, prevBlockTrieDB ethdb.Database) uint64 {

// 	// state trie
// 	config := triedb.HashDefaults
// 	triedb := triedb.NewDatabase(oldDB, config)
// 	t, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
// 	if err != nil {
// 		log.Fatalf("new state trie: %s", err)
// 	}

// 	// for all existing leaf nodes, update lastest blockid
// 	base_snap_leaf_num := uint64(0)
// 	iter, err := t.NodeIterator(nil)
// 	if err != nil {
// 		log.Fatalf("Failed to create iterator: %v", err)
// 	}
// 	for iter.Next(true) {
// 		if iter.Leaf() {
// 			*total_leaf_node_num += 1
// 			base_snap_leaf_num += 1
// 			accountHex := iter.Path()
// 			// 1.append to skip list
// 			memory_pool.AppendVersionList(accountHex, baseBlockNumber)
// 			// 2.construct changed subtree, convert old node to in-memory new proof node,
// 			//		but some in-memory new nodes may contain stale child blockid
// 			// 3.update lastest blockid for each node to prevBlockTrieDB: key=path, value=lastest blockid
// 			accountProof := iter.MyLeafProof_gen_path_store(prevBlockTrieDB, baseBlockNumber, baseBlockNumber)

// 			// why 得到所有latest node blockid 之后? 因为delta block 不知道child node的 blockid
// 			// baseblock 假设所有 node 的blockid 都是 baseBlockNumber
// 			// 4.得到所有的lastest node blockid之后， 更新in-memory prooflist,
// 			// 将每条path中的node对应到最新的node, 所有node更新自己的blockid以及child blockid

// 			// 5. in-memory prooflist存入proofDB
// 			accountHexStr := string(accountHex)
// 			memory_pool.PutProof([]byte(accountHexStr), baseBlockNumber, accountProof)

// 			if base_snap_leaf_num%100 == 0 {
// 				fmt.Printf("\rBase Block %d, leaf node num: %d", baseBlockNumber, base_snap_leaf_num)
// 				log.Printf("Base Block %d, leaf node num: %d\n", baseBlockNumber, base_snap_leaf_num)
// 			}
// 		}
// 	}
// 	print("\n")
// 	// for testing, print changed paths
// 	return base_snap_leaf_num
// }

type AccountHexNibble = [65]byte
type AccountStateKey = [32]byte

func Gen_for_one_block_delta_only_stateTrie(blockNumber uint64, selected_block *types.Block,
	oldDB ethdb.Database,
	stateTrie_memory_pool *MyMemoryPool, stateTrie_prevBlockDB ethdb.Database,
	baseBlockNumber uint64, metrics *GenPathStore_Metrics) map[string]*[]trie.MyNode {

	acitiveAccountSet := fetch_accounts_for_selected_block(oldDB, selected_block, blockNumber)

	// 1.append to skip list
	for _, account := range acitiveAccountSet {
		stateTrie_memory_pool.AppendVersionList(account, blockNumber)
	}

	// state trie
	config := triedb.HashDefaults
	triedb := triedb.NewDatabase(oldDB, config)
	state_trie, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}

	// only for changed subtree, update prevBlockTrieDB, update in-memory prooflist
	changed_paths := make(map[common.Address]*[]trie.MyNode) // key=string(hex path), value=root-to-leaf path nodes
	// var leafNodeNum, validLeafNodeNum int
	for _, account := range acitiveAccountSet {
		accountHexNibble := trie.AddressToStateHexNibbles(account)
		accountKeyBytes := trie.AddressToStateKey(account)
		iter, err := state_trie.NodeIterator(accountKeyBytes)
		if err != nil {
			log.Fatalf("Failed to create iterator: %v", err)
		}
		tmp_cnt := 0
		for iter.Next(true) {
			if iter.Leaf() {
				// leafNodeNum++
				if !bytes.Equal(iter.Path(), accountHexNibble) {
					// log.Fatalf("NodeIterator not match: %v, %v\n", iter.Path(), accountHex)
					tmp_cnt++
					if tmp_cnt%1000 == 0 {
						fmt.Printf("\rWarning: continuously skip %d leaves", tmp_cnt)
					}
					if tmp_cnt > 50000 {
						fmt.Printf("\n Too many skips, give up this account %s\n", account.Hex())
						tmp_cnt = 0
						break
					}
				}
				if tmp_cnt > 0 {
					fmt.Printf("\n")
					tmp_cnt = 0
				}

				// fmt.Printf("\rAccount %s, hexNibble(%d): %v\n", account.Hex(), len(accountHexNibble), accountHexNibble)
				// fmt.Printf("\rAccount %s, addr(%d): %v\n", account.Hex(), len(account), account[:])
				// validLeafNodeNum++

				// 2.construct changed subtree, convert old node to in-memory new proof node,
				//		but some in-memory new nodes may contain stale child blockid
				// 3.update lastest blockid for each node to prevBlockTrieDB: key=path, value=lastest blockid
				accountProof := iter.MyLeafProof_gen_path_store(stateTrie_prevBlockDB, blockNumber, baseBlockNumber)
				changed_paths[account] = &accountProof
				// todo: alternatively, write all lastest nodes to tmpTrieDB
				//     currently, only write latest node blockid to prevBlockTrieDB, no trie structure
				break
			}
		}
	}
	// 4.得到所有的lastest node blockid之后， 更新in-memory prooflist, 将每条path中的node对应到最新的node, 所有node更新自己的blockid以及child blockid
	for _, proof := range changed_paths {
		// update node blockid and child blockid
		for i := len(*proof) - 1; i >= 0; i-- {
			node := (*proof)[i]
			switch node.(type) {
			case *trie.MyValueNode:
				buf, err := stateTrie_prevBlockDB.Get(node.GetPath())
				if err != nil {
					log.Fatalf("Failed to get lastest blockid for node %v: %v", node.GetPath(), err)
				}
				node.SetBlockNumber(binary.BigEndian.Uint64(buf))
			case *trie.MyHashNode:
				buf, err := stateTrie_prevBlockDB.Get(node.GetPath())
				if err != nil {
					log.Fatalf("Failed to get lastest blockid for node %v: %v", node.GetPath(), err)
				}
				node.SetBlockNumber(binary.BigEndian.Uint64(buf))
			case *trie.MyShortNode:
				buf, err := stateTrie_prevBlockDB.Get(node.GetPath())
				if err != nil {
					log.Fatalf("Failed to get lastest blockid for node %v: %v", node.GetPath(), err)
				}
				node.SetBlockNumber(binary.BigEndian.Uint64(buf))
				// child blockid
				childPath := (*proof)[i+1].GetPath()
				if !bytes.HasPrefix(childPath, node.GetPath()) {
					panic("child path not match")
				}
				childBlockidBuf, err := stateTrie_prevBlockDB.Get(childPath)
				if err != nil {
					log.Fatalf("Failed to get lastest blockid for node %v: %v", childPath, err)
				}
				childBlockid := binary.BigEndian.Uint64(childBlockidBuf)
				newChildPointer := trie.MyNodeID{Path: childPath, BlockNumber: childBlockid}
				node.SetChildrenPointer(newChildPointer, 0)
				// update in-memory child, may has been updated
				// node.(*trie.MyShortNode).Val.(*trie.MyValueNode).SetBlockNumber(childBlockid)
			case *trie.MyFullNode:
				buf, err := stateTrie_prevBlockDB.Get(node.GetPath())
				if err != nil {
					log.Fatalf("Failed to get lastest blockid for node %v: %v", node.GetPath(), err)
				}
				node.SetBlockNumber(binary.BigEndian.Uint64(buf))
				// child blockid
				fullNodePath := node.GetPath()
				for i := 0; i < 16; i++ {
					// 创建独立的 childPath，避免引用问题
					childPath := make([]byte, len(fullNodePath)+1)
					copy(childPath, fullNodePath)
					childPath[len(fullNodePath)] = byte(i)
					childBlockidBuf, err := stateTrie_prevBlockDB.Get(childPath)
					if err != nil {
						log.Fatalf("Failed to get lastest blockid for node %v: %v", childPath, err)
					}
					childBlockid := binary.BigEndian.Uint64(childBlockidBuf)
					newChildPointer := trie.MyNodeID{Path: childPath, BlockNumber: childBlockid}
					node.SetChildrenPointer(newChildPointer, uint8(i))
					// update in-memory child, may has been updated
					// if node.(*trie.MyFullNode).Children[i] != nil {
					// 	node.(*trie.MyFullNode).Children[i].SetBlockNumber(childBlockid)
					// }
				}
			default:
				log.Fatalf("Unknown node type: %T\n", node)
			}
		}
	}
	// 5. in-memory prooflist存入proofDB
	for account, proof := range changed_paths {
		stateTrie_memory_pool.PutProof(account, blockNumber, *proof)
	}

	metrics.TotalAccountNum += len(changed_paths)
	if blockNumber%100 == 0 {
		fmt.Printf("Block %d, total account num: %d\n", blockNumber, metrics.TotalAccountNum)
		log.Printf("Block %d, total account num: %d\n", blockNumber, metrics.TotalAccountNum)
	}
	// for testing, print changed paths
	// return changed_paths
	return nil
}

// todo
// func Gen_for_one_block_delta_with_storageTrie(blockNumber uint64, selected_block *types.Block,
// 	oldDB ethdb.Database,
// 	stateTrie_memory_pool *MyMemoryPool, stateTrie_prevBlockDB ethdb.Database,
// 	storageTrie_memory_pool *MyMemoryPool, storageTrie_prevBlockDB ethdb.Database,
// 	baseBlockNumber uint64, metrics *GenPathStore_Metrics) map[string]*[]trie.MyNode {

// 	acitiveAccountSet := fetch_accounts_for_selected_block(oldDB, selected_block, blockNumber)
// 	// sorted account hex
// 	activeAccountHexs := make([][]byte, 0)
// 	HexToAccount := make(map[string]common.Address) // reverse map
// 	for _, account := range acitiveAccountSet {
// 		accountHex := trie.AddressToStateHexNibbles(account)
// 		activeAccountHexs = append(activeAccountHexs, accountHex)
// 		HexToAccount[string(accountHex)] = account
// 	}
// 	sort.Slice(activeAccountHexs, func(i, j int) bool { return bytes.Compare(activeAccountHexs[i], activeAccountHexs[j]) < 0 })

// 	// 1.append to skip list
// 	for _, account := range acitiveAccountSet {
// 		stateTrie_memory_pool.AppendVersionList(account, blockNumber)
// 	}

// 	// state trie
// 	config := triedb.HashDefaults
// 	triedb := triedb.NewDatabase(oldDB, config)
// 	state_trie, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
// 	if err != nil {
// 		log.Fatalf("new state trie: %s", err)
// 	}

// 	// only for changed subtree, update prevBlockTrieDB, update in-memory prooflist
// 	changed_paths := make(map[string]*[]trie.MyNode) // key=string(hex path), value=root-to-leaf path nodes
// 	// var leafNodeNum, validLeafNodeNum int
// 	for _, accountHex := range activeAccountHexs {
// 		accountKeyBytes := trie.AddressToStateKey(HexToAccount[string(accountHex)])
// 		iter, err := state_trie.NodeIterator(accountKeyBytes)
// 		if err != nil {
// 			log.Fatalf("Failed to create iterator: %v", err)
// 		}
// 		tmp_cnt := 0
// 		for iter.Next(true) {
// 			if iter.Leaf() {
// 				// leafNodeNum++
// 				if !bytes.Equal(iter.Path(), accountHex) {
// 					// log.Fatalf("NodeIterator not match: %v, %v\n", iter.Path(), accountHex)
// 					tmp_cnt++
// 					if tmp_cnt%1000 == 0 {
// 						fmt.Printf("\rWarning: continuously skip %d leaves", tmp_cnt)
// 					}
// 					if tmp_cnt > 50000 {
// 						fmt.Printf("\n Too many skips, give up this account %s\n", HexToAccount[string(accountHex)].Hex())
// 						tmp_cnt = 0
// 						break
// 					}
// 				}
// 				if tmp_cnt > 0 {
// 					fmt.Printf("\n")
// 					tmp_cnt = 0
// 				}

// 				// validLeafNodeNum++
// 				hexPath := iter.Path()

// 				// 2.construct changed subtree, convert old node to in-memory new proof node,
// 				//		but some in-memory new nodes may contain stale child blockid
// 				// 3.update lastest blockid for each node to prevBlockTrieDB: key=path, value=lastest blockid
// 				accountProof := iter.MyLeafProof_gen_path_store(stateTrie_prevBlockDB, blockNumber, baseBlockNumber)
// 				changed_paths[string(hexPath)] = &accountProof
// 				// todo: alternatively, write all lastest nodes to tmpTrieDB
// 				//     currently, only write latest node blockid to prevBlockTrieDB, no trie structure

// 				// check if is contract account
// 				stateAccount, err := state_trie.GetAccount(HexToAccount[string(accountHex)])
// 				if err != nil {
// 					log.Fatalf("Failed to get account: %v", err)
// 				}
// 				if stateAccount != nil {
// 					storage_root := stateAccount.Root
// 					if storage_root != (common.Hash{}) && storage_root != types.EmptyRootHash {
// 						// todo: identify changed slots
// 						// metrics.TotalContractNum += 1

// 						// write address to contract_address_file
// 						// format: address,blockNumber\n
// 						Contract_address_file_handler.WriteString(HexToAccount[string(accountHex)].Hex() + "," + strconv.FormatUint(blockNumber, 10) + "\n")
// 						// fmt.Printf("block %d, contract %s, storageRoot %s\n", blockNumber, HexToAccount[string(accountHex)].Hex(), storage_root.Hex())

// 						// read contract storage
// 						block_state_root := selected_block.Root()
// 						contractAddr := HexToAccount[string(accountHex)]
// 						storage_trie_id := trie.StorageTrieID(block_state_root, crypto.Keccak256Hash(contractAddr.Bytes()), storage_root)
// 						storage_trie, err := trie.NewStateTrie(storage_trie_id, triedb)
// 						if err != nil {
// 							log.Fatalf("open storage trie error: %s", err)
// 						}

// 						// only slot 0
// 						storage_key_int := make([]int64, 0)
// 						storage_key_int = append(storage_key_int, 0)
// 						storage_keys := make([]common.Hash, 0)
// 						for _, key_int := range storage_key_int {
// 							key := common.BigToHash(big.NewInt(key_int))
// 							storage_keys = append(storage_keys, key)
// 						}
// 						for _, key := range storage_keys {
// 							storage_keyBytes := crypto.Keccak256(key.Bytes())
// 							storage_keyHex := trie.KeybytesToHex(storage_keyBytes)
// 							// int 0, key 0x0000000000000000000000000000000000000000000000000000000000000000,
// 							// len=32, keyBytes: [41 13 236 217 84 139 98 168 214 3 69 169 136 56 111 200 75 166 188 149 72 64 8 246 54 47 147 22 14 243 229 99]
// 							// len=64, keyHex: [2 9 0 13 14 12 13 9 5 4 8 11 6 2 10 8 13 6 0 3 4 5 10 9 8 8 3 8 6 15 12 8 4 11 10 6 11 12 9 5 4 8 4 0 0 8 15 6 3 6 2 15 9 3 1 6 0 14 15 3 14 5 6 3 16]
// 							// fmt.Printf("int 0, key %v, keyBytes: %v, keyHex: %v\n", common.BigToHash(big.NewInt(0)), storage_keyBytes, storage_keyHex)

// 							storage_iter, err := storage_trie.NodeIterator(storage_keyBytes)
// 							if err != nil {
// 								log.Fatalf("Failed to create storage iterator: %v", err)
// 							}
// 							for storage_iter.Next(true) {
// 								if storage_iter.Leaf() {
// 									currentPath := storage_iter.Path()

// 									if !bytes.Equal(storage_keyHex, currentPath) {
// 										log.Printf("PATH MISMATCH DETAILS:")
// 										log.Printf("  Expected: % 02x (len=%d)", storage_keyHex, len(storage_keyHex))
// 										log.Printf("  Received: % 02x (len=%d)", currentPath, len(currentPath))
// 										break
// 									}

// 									metrics.TotalContractNum += 1 // only slot 0

// 									fmt.Printf("block %d, contract %s\n", blockNumber, HexToAccount[string(accountHex)].Hex())

// 									// for one storage slot, get proof
// 									// todo: sepearte storage trie and state trie db
// 									// for storage trie, create prevBlockTrieDB, proofDB
// 									storageProof := storage_iter.MyLeafProof_gen_path_store(storageTrie_prevBlockDB, blockNumber, baseBlockNumber)
// 									// write to new storage trie db
// 									// key = contract address + storageKeyBytes + blkNumber
// 									// todo: replace accountHex with contract account address/contract account keybytes
// 									storageTrie_memory_pool.AppendVersionList(HexToAccount[string(accountHex)], blockNumber)
// 									storageTrie_memory_pool.PutStorageSlot(accountHex, blockNumber, storage_keyBytes, storageProof)
// 									break
// 								}
// 							}
// 						}
// 						// read all storage slots keys
// 						// all_storage_keys, err := storage_trie.MyTraverseStorageTrieKeys()
// 						// if err != nil {
// 						// 	log.Fatalf("Failed to traverse storage trie: %v", err)
// 						// }
// 						// metrics.StorageSlotNum_of_all_Contracts += len(all_storage_keys)
// 						// all_storage_keybytes := make([][]byte, len(all_storage_keys))
// 						// for i, keyStr := range all_storage_keys {
// 						// 	all_storage_keybytes[i] = []byte(keyStr)
// 						// }
// 						// for _, storage_keyBytes := range all_storage_keybytes {
// 						// 	storage_keyHex := trie.HexToKeybytes(storage_keyBytes)
// 						// 	storage_iter, err := storage_trie.NodeIterator(storage_keyBytes)
// 						// 	if err != nil {
// 						// 		log.Fatalf("Failed to create storage iterator: %v", err)
// 						// 	}
// 						// 	for storage_iter.Next(true) {
// 						// 		if storage_iter.Leaf() {
// 						// 			if !bytes.Equal(iter.Path(), storage_keyHex) {
// 						// 				log.Default().Printf("storage key not match: %v\n", storage_iter.Path())
// 						// 				break
// 						// 			} else {
// 						// 				// for one storage slot, get proof
// 						// 				// todo: sepearte storage trie and state trie db
// 						// 				// for storage trie, create prevBlockTrieDB, proofDB
// 						// 				storageProof := storage_iter.MyLeafProof_gen_path_store(stateTrie_prevBlockDB, blockNumber, baseBlockNumber)
// 						// 				// write to new storage trie db
// 						// 				storage_keyHexStr := string(storage_keyHex)
// 						// 				storageTrie_memory_pool.PutProof([]byte(storage_keyHexStr), blockNumber, storageProof)
// 						// 				break
// 						// 			}
// 						// 		}
// 						// 	}
// 						// }
// 						// storage_iter, err := storage_trie.NodeIterator(nil)
// 						// if err != nil {
// 						// 	log.Fatalf("Failed to create storage iterator: %v", err)
// 						// }
// 						// for storage_iter.Next(true) {
// 						// 	if storage_iter.Leaf() {
// 						// 		// for one storage slot, get proof
// 						// 		metrics.StorageSlotNum_of_all_Contracts += 1
// 						// 		storageProof := storage_iter.MyLeafProof_gen_path_store(storageTrie_prevBlockDB, blockNumber, baseBlockNumber)
// 						// 		// write to new storage trie db
// 						// 		storage_keyHex := storage_iter.Path()
// 						// 		storage_keyHexStr := string(storage_keyHex)
// 						// 		storageTrie_memory_pool.PutProof([]byte(storage_keyHexStr), blockNumber, storageProof)
// 						// 	}
// 						// }
// 					}
// 				}

// 				break
// 			}
// 		}
// 	}
// 	// 4.得到所有的lastest node blockid之后， 更新in-memory prooflist, 将每条path中的node对应到最新的node, 所有node更新自己的blockid以及child blockid
// 	for _, proof := range changed_paths {
// 		// update node blockid and child blockid
// 		for i := len(*proof) - 1; i >= 0; i-- {
// 			node := (*proof)[i]
// 			switch node.(type) {
// 			case *trie.MyValueNode:
// 				buf, err := stateTrie_prevBlockDB.Get(node.GetPath())
// 				if err != nil {
// 					log.Fatalf("Failed to get lastest blockid for node %v: %v", node.GetPath(), err)
// 				}
// 				node.SetBlockNumber(binary.BigEndian.Uint64(buf))
// 			case *trie.MyHashNode:
// 				buf, err := stateTrie_prevBlockDB.Get(node.GetPath())
// 				if err != nil {
// 					log.Fatalf("Failed to get lastest blockid for node %v: %v", node.GetPath(), err)
// 				}
// 				node.SetBlockNumber(binary.BigEndian.Uint64(buf))
// 			case *trie.MyShortNode:
// 				buf, err := stateTrie_prevBlockDB.Get(node.GetPath())
// 				if err != nil {
// 					log.Fatalf("Failed to get lastest blockid for node %v: %v", node.GetPath(), err)
// 				}
// 				node.SetBlockNumber(binary.BigEndian.Uint64(buf))
// 				// child blockid
// 				childPath := (*proof)[i+1].GetPath()
// 				if !bytes.HasPrefix(childPath, node.GetPath()) {
// 					panic("child path not match")
// 				}
// 				childBlockidBuf, err := stateTrie_prevBlockDB.Get(childPath)
// 				if err != nil {
// 					log.Fatalf("Failed to get lastest blockid for node %v: %v", childPath, err)
// 				}
// 				childBlockid := binary.BigEndian.Uint64(childBlockidBuf)
// 				newChildPointer := trie.MyNodeID{Path: childPath, BlockNumber: childBlockid}
// 				node.SetChildrenPointer(newChildPointer, 0)
// 				// update in-memory child, may has been updated
// 				// node.(*trie.MyShortNode).Val.(*trie.MyValueNode).SetBlockNumber(childBlockid)
// 			case *trie.MyFullNode:
// 				buf, err := stateTrie_prevBlockDB.Get(node.GetPath())
// 				if err != nil {
// 					log.Fatalf("Failed to get lastest blockid for node %v: %v", node.GetPath(), err)
// 				}
// 				node.SetBlockNumber(binary.BigEndian.Uint64(buf))
// 				// child blockid
// 				fullNodePath := node.GetPath()
// 				for i := 0; i < 16; i++ {
// 					// 创建独立的 childPath，避免引用问题
// 					childPath := make([]byte, len(fullNodePath)+1)
// 					copy(childPath, fullNodePath)
// 					childPath[len(fullNodePath)] = byte(i)
// 					childBlockidBuf, err := stateTrie_prevBlockDB.Get(childPath)
// 					if err != nil {
// 						log.Fatalf("Failed to get lastest blockid for node %v: %v", childPath, err)
// 					}
// 					childBlockid := binary.BigEndian.Uint64(childBlockidBuf)
// 					newChildPointer := trie.MyNodeID{Path: childPath, BlockNumber: childBlockid}
// 					node.SetChildrenPointer(newChildPointer, uint8(i))
// 					// update in-memory child, may has been updated
// 					// if node.(*trie.MyFullNode).Children[i] != nil {
// 					// 	node.(*trie.MyFullNode).Children[i].SetBlockNumber(childBlockid)
// 					// }
// 				}
// 			default:
// 				log.Fatalf("Unknown node type: %T\n", node)
// 			}
// 		}
// 	}
// 	// 5. in-memory prooflist存入proofDB
// 	for accountHexStr, proof := range changed_paths {
// 		stateTrie_memory_pool.PutProof([]byte(accountHexStr), blockNumber, *proof)
// 	}

//		metrics.TotalAccountNum += len(changed_paths)
//		if blockNumber%100 == 0 {
//			metrics.AvgStorageSlotNum_of_Contracts = float64(metrics.StorageSlotNum_of_all_Contracts) / float64(metrics.TotalContractNum)
//			contract_portion := float64(metrics.TotalContractNum) / float64(metrics.TotalAccountNum)
//			fmt.Printf("Block %d, total account num: %d, contract num: %d(%.2f), total slot num %d, avg slot num %.2f \n", blockNumber, metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
//			log.Printf("Block %d, total account num: %d, contract num: %d(%.2f), total slot num %d, avg slot num %.2f \n", blockNumber, metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
//		}
//		// for testing, print changed paths
//		// return changed_paths
//		return nil
//	}

// todo
// func Gen_for_one_block_delta_only_storageTrie(blockNumber uint64, selected_block *types.Block,
// 	oldDB ethdb.Database,
// 	stateTrie_memory_pool *MyMemoryPool, stateTrie_prevBlockDB ethdb.Database,
// 	storageTrie_memory_pool *MyMemoryPool, storageTrie_prevBlockDB ethdb.Database,
// 	baseBlockNumber uint64, metrics *GenPathStore_Metrics) map[string]*[]trie.MyNode {

// 	acitiveAccountSet := fetch_accounts_for_selected_block(oldDB, selected_block, blockNumber)
// 	// sorted account hex
// 	activeAccountHexs := make([][]byte, 0)
// 	HexToAccount := make(map[string]common.Address) // reverse map
// 	for _, account := range acitiveAccountSet {
// 		accountHex := trie.AddressToStateHexNibbles(account)
// 		activeAccountHexs = append(activeAccountHexs, accountHex)
// 		HexToAccount[string(accountHex)] = account
// 	}
// 	sort.Slice(activeAccountHexs, func(i, j int) bool { return bytes.Compare(activeAccountHexs[i], activeAccountHexs[j]) < 0 })

// 	// 1.append to skip list
// 	for _, accountHex := range activeAccountHexs {
// 		stateTrie_memory_pool.AppendVersionList(accountHex, blockNumber)
// 	}

// 	// state trie
// 	config := triedb.HashDefaults
// 	triedb := triedb.NewDatabase(oldDB, config)
// 	state_trie, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
// 	if err != nil {
// 		log.Fatalf("new state trie: %s", err)
// 	}

// 	// only for changed subtree, update prevBlockTrieDB, update in-memory prooflist
// 	// changed_paths := make(map[string]*[]trie.MyNode) // key=string(hex path), value=root-to-leaf path nodes
// 	// var leafNodeNum, validLeafNodeNum int
// 	for _, accountHex := range activeAccountHexs {
// 		accountKeyBytes := trie.AddressToStateKey(HexToAccount[string(accountHex)])
// 		iter, err := state_trie.NodeIterator(accountKeyBytes)
// 		if err != nil {
// 			log.Fatalf("Failed to create iterator: %v", err)
// 		}
// 		tmp_cnt := 0
// 		for iter.Next(true) {
// 			if iter.Leaf() {
// 				// leafNodeNum++
// 				if !bytes.Equal(iter.Path(), accountHex) {
// 					// log.Fatalf("NodeIterator not match: %v, %v\n", iter.Path(), accountHex)
// 					tmp_cnt++
// 					if tmp_cnt%1000 == 0 {
// 						fmt.Printf("\rWarning: continuously skip %d leaves", tmp_cnt)
// 					}
// 					if tmp_cnt > 50000 {
// 						fmt.Printf("\n Too many skips, give up this account %s\n", HexToAccount[string(accountHex)].Hex())
// 						tmp_cnt = 0
// 						break
// 					}
// 				}
// 				if tmp_cnt > 0 {
// 					fmt.Printf("\n")
// 					tmp_cnt = 0
// 				}

// 				// check if is contract account
// 				stateAccount, err := state_trie.GetAccount(HexToAccount[string(accountHex)])
// 				if err != nil {
// 					log.Fatalf("Failed to get account: %v", err)
// 				}
// 				if stateAccount != nil {

// 					storage_root := stateAccount.Root
// 					if storage_root != (common.Hash{}) && storage_root != types.EmptyRootHash {
// 						metrics.TotalContractNum += 1

// 						// write address to contract_address_file
// 						// format: address,blockNumber\n
// 						Contract_address_file_handler.WriteString(HexToAccount[string(accountHex)].Hex() + "," + strconv.FormatUint(blockNumber, 10) + "\n")
// 						fmt.Printf("block %d, contract %s, storageRoot %s\n", blockNumber, HexToAccount[string(accountHex)].Hex(), storage_root.Hex())

// 						// read contract storage
// 						block_state_root := selected_block.Root()
// 						contractAddr := HexToAccount[string(accountHex)]
// 						storage_trie_id := trie.StorageTrieID(block_state_root, crypto.Keccak256Hash(contractAddr.Bytes()), storage_root)
// 						storage_trie, err := trie.NewStateTrie(storage_trie_id, triedb)
// 						if err != nil {
// 							log.Fatalf("open storage trie error: %s", err)
// 						}
// 						storage_iter, err := storage_trie.NodeIterator(nil)
// 						if err != nil {
// 							log.Fatalf("Failed to create storage iterator: %v", err)
// 						}
// 						for storage_iter.Next(true) {
// 							if storage_iter.Leaf() {
// 								// for one storage slot, get proof
// 								metrics.StorageSlotNum_of_all_Contracts += 1
// 								storageProof := storage_iter.MyLeafProof_gen_path_store(storageTrie_prevBlockDB, blockNumber, baseBlockNumber)
// 								// write to new storage trie db
// 								storage_keyHex := storage_iter.Path()
// 								storage_keyHexStr := string(storage_keyHex)
// 								fmt.Printf("Block %d, contract %s, storage key %v\n", blockNumber, contractAddr.Hex(), storage_keyHex)

// 								storageTrie_memory_pool.AppendVersionList(accountHex, blockNumber)
// 								storageTrie_memory_pool.PutProof([]byte(storage_keyHexStr), blockNumber, storageProof)
// 							}
// 						}
// 					}
// 				}

// 				break
// 			}
// 		}
// 	}

// 	if blockNumber%100 == 0 {
// 		if metrics.TotalContractNum > 0 {
// 			metrics.AvgStorageSlotNum_of_Contracts = float64(metrics.StorageSlotNum_of_all_Contracts) / float64(metrics.TotalContractNum)
// 		} else {
// 			metrics.AvgStorageSlotNum_of_Contracts = 0
// 		}
// 		contract_portion := float64(0)
// 		if metrics.TotalAccountNum > 0 {
// 			contract_portion = float64(metrics.TotalContractNum) / float64(metrics.TotalAccountNum)
// 		}
// 		fmt.Printf("Block %d, total account num: %d, contract num: %d(%.2f), total slot num %d, avg slot num %.2f \n", blockNumber, metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
// 		log.Printf("Block %d, total account num: %d, contract num: %d(%.2f), total slot num %d, avg slot num %.2f \n", blockNumber, metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
// 	}
// 	// for testing, print changed paths
// 	// return changed_paths
// 	return nil
// }

func ReadContractStorage(oldDB ethdb.Database, blockNumber uint64, contractAddr common.Address, storageRoot common.Hash) {
	// init state.database with ethdb.Database
	tmp_db := state.NewDatabase(oldDB)
	// assume snap is nil
	statedb, err := state.New(storageRoot, tmp_db, nil)

	if err != nil {
		log.Fatalf("Failed to create state database: %v", err)
	}
	// check storage root
	root2 := statedb.GetStorageRoot(contractAddr)
	if root2 != storageRoot {
		log.Fatalf("Failed to get storage root: %v, %v", root2, storageRoot)
	}
	// read contract code
	code := statedb.GetCode(contractAddr)
	if len(code) == 0 {
		log.Fatalf("Failed to get contract code")
	}
	// read storage slot, follow GetProof()
	storage_keys := []common.Hash{
		common.BigToHash(big.NewInt(0)),
		common.BigToHash(big.NewInt(1)),
		common.BigToHash(big.NewInt(2)),
	}
	for _, key := range storage_keys {
		value := statedb.GetState(contractAddr, key)
		fmt.Printf("Block %d, contract %s, storage key %s, value %s\n", blockNumber, contractAddr.Hex(), key.Hex(), value.Hex())
	}

}

func ensureDirExists(dirPath string) error {
	// 检查目录是否存在
	info, err := os.Stat(dirPath)
	if os.IsNotExist(err) {
		// 如果目录不存在，则创建
		err := os.MkdirAll(dirPath, os.ModePerm)
		if err != nil {
			return err
		}
		log.Printf("Directory %s created successfully", dirPath)
	} else if err != nil {
		// 如果发生其他错误，返回错误信息
		return err
	} else if !info.IsDir() {
		// 如果路径存在但不是目录，返回错误
		return &os.PathError{Op: "mkdir", Path: dirPath, Err: os.ErrInvalid}
	}
	return nil
}

// fine-tune: cache size of each DB
// func Start_gen_path_store_pebbledb(chainDataPath string,
// 	proofDBPath string, verionlistDBPath string, prevBlockDBPath string,
// 	startBlockNumber uint64, endBlockNumber uint64, baseBlockNumber uint64) {
// 	log.Printf("Start generating path store from block %d to %d, baseBlock=%d\n", startBlockNumber, endBlockNumber, baseBlockNumber)

// 	// oldDB, err := rawdb.NewPebbleDBDatabase(chainDataPath, 10240, 2000, "", true, false)
// 	ancientPath := filepath.Join(chainDataPath, "ancient")
// 	oldDB, err := rawdb.Open(rawdb.OpenOptions{
// 		Type:              "pebble",
// 		Directory:         chainDataPath,
// 		AncientsDirectory: ancientPath,
// 		Cache:             10240, // 10GB
// 		Handles:           200,
// 		Namespace:         "",
// 		ReadOnly:          true,
// 		Ephemeral:         false,
// 	})
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
// 	}
// 	defer oldDB.Close()

// 	// 检查并创建新数据库目录
// 	if err := ensureDirExists(proofDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}
// 	if err := ensureDirExists(prevBlockDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}
// 	if err := ensureDirExists(verionlistDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}

// 	proofDB, err := rawdb.NewPebbleDBDatabase(proofDBPath, 20480, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", proofDBPath, err)
// 	}
// 	defer proofDB.Close()

// 	prevBlockDB, err := rawdb.NewPebbleDBDatabase(prevBlockDBPath, 10240, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", prevBlockDBPath, err)
// 	}
// 	defer prevBlockDB.Close()

// 	versionlistDB, err := rawdb.NewPebbleDBDatabase(verionlistDBPath, 10240, 2000, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", verionlistDBPath, err)
// 	}
// 	defer versionlistDB.Close()

// 	Start_gen_path_store(oldDB, proofDB, prevBlockDB, versionlistDB, startBlockNumber, endBlockNumber, baseBlockNumber)
// }

func Start_gen_path_store_leveldb_only_stateTrie(chainDataPath string,
	myStoreDir string, startBlockNumber uint64, endBlockNumber uint64, baseBlockNumber uint64) {
	log.Printf("Start generating path store from block %d to %d, baseBlock=%d\n", startBlockNumber, endBlockNumber, baseBlockNumber)

	// oldDB, err := rawdb.NewLevelDBDatabase(chainDataPath, 10240, 2000, "", true)
	ancientPath := filepath.Join(chainDataPath, "ancient")
	oldDB, err := rawdb.Open(rawdb.OpenOptions{
		Type:              "leveldb",
		Directory:         chainDataPath,
		AncientsDirectory: ancientPath,
		Cache:             40960, // 40GB
		Handles:           500,
		Namespace:         "",
		ReadOnly:          true,
		Ephemeral:         false,
	})
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer oldDB.Close()

	// 检查并创建新数据库目录
	stateTrie_proofDBPath := myStoreDir + "/stateTrie_proof_path_store"
	fmt.Printf("stateTrie_proofDBPath: %s\n", stateTrie_proofDBPath)
	stateTrie_prevBlockDBPath := myStoreDir + "/stateTrie_prevBlock_store"
	stateTrie_verionlistDBPath := myStoreDir + "/stateTrie_versionlist_store"
	if err := ensureDirExists(stateTrie_proofDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(stateTrie_prevBlockDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(stateTrie_verionlistDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}

	stateTrie_proofDB, err := rawdb.NewPebbleDBDatabase(stateTrie_proofDBPath, 30720, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_proofDBPath, err)
	}
	defer stateTrie_proofDB.Close()

	stateTrie_prevBlockDB, err := rawdb.NewPebbleDBDatabase(stateTrie_prevBlockDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_prevBlockDBPath, err)
	}
	defer stateTrie_prevBlockDB.Close()

	stateTrie_versionlistDB, err := rawdb.NewPebbleDBDatabase(stateTrie_verionlistDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_verionlistDBPath, err)
	}
	defer stateTrie_versionlistDB.Close()

	Start_gen_path_store_only_stateTrie(oldDB, stateTrie_proofDB, stateTrie_prevBlockDB, stateTrie_versionlistDB,
		startBlockNumber, endBlockNumber, baseBlockNumber)
}

// todo
// func Append_StorageTrie_for_contract(chainDataPath string,
// 	myStoreDir string, startBlockNumber uint64, endBlockNumber uint64, baseBlockNumber uint64,
// 	contractAddr common.Address) {

// 	log.Printf("Start generating path store from block %d to %d, baseBlock=%d\n", startBlockNumber, endBlockNumber, baseBlockNumber)

// 	// oldDB, err := rawdb.NewLevelDBDatabase(chainDataPath, 10240, 2000, "", true)
// 	ancientPath := filepath.Join(chainDataPath, "ancient")
// 	oldDB, err := rawdb.Open(rawdb.OpenOptions{
// 		Type:              "leveldb",
// 		Directory:         chainDataPath,
// 		AncientsDirectory: ancientPath,
// 		Cache:             40960, // 40GB
// 		Handles:           500,
// 		Namespace:         "",
// 		ReadOnly:          true,
// 		Ephemeral:         false,
// 	})
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
// 	}
// 	defer oldDB.Close()

// 	// state trie
// 	stateTrie_proofDBPath := myStoreDir + "/stateTrie_proof_path_store"
// 	stateTrie_prevBlockDBPath := myStoreDir + "/stateTrie_prevBlock_store"
// 	stateTrie_verionlistDBPath := myStoreDir + "/stateTrie_versionlist_store"
// 	if err := ensureDirExists(stateTrie_proofDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}
// 	if err := ensureDirExists(stateTrie_prevBlockDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}
// 	if err := ensureDirExists(stateTrie_verionlistDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}

// 	stateTrie_proofDB, err := rawdb.NewPebbleDBDatabase(stateTrie_proofDBPath, 30720, 200, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", stateTrie_proofDBPath, err)
// 	}
// 	defer stateTrie_proofDB.Close()

// 	stateTrie_prevBlockDB, err := rawdb.NewPebbleDBDatabase(stateTrie_prevBlockDBPath, 10240, 200, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", stateTrie_prevBlockDBPath, err)
// 	}
// 	defer stateTrie_prevBlockDB.Close()

// 	stateTrie_versionlistDB, err := rawdb.NewPebbleDBDatabase(stateTrie_verionlistDBPath, 10240, 200, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", stateTrie_verionlistDBPath, err)
// 	}
// 	defer stateTrie_versionlistDB.Close()

// 	// storage trie

// 	storageTrie_proofDBPath := myStoreDir + "/storageTrie_proof_path_store"
// 	storageTrie_prevBlockDBPath := myStoreDir + "/storageTrie_prevBlock_store"
// 	storageTrie_verionlistDBPath := myStoreDir + "/storageTrie_versionlist_store"
// 	// os delete directory for testing
// 	// err = os.RemoveAll(storageTrie_proofDBPath)
// 	// if err != nil {
// 	// 	fmt.Printf("Error deleting directory: %v\n", err)
// 	// }
// 	// err = os.RemoveAll(storageTrie_prevBlockDBPath)
// 	// if err != nil {
// 	// 	fmt.Printf("Error deleting directory: %v\n", err)
// 	// }
// 	// err = os.RemoveAll(storageTrie_verionlistDBPath)
// 	// if err != nil {
// 	// 	fmt.Printf("Error deleting directory: %v\n", err)
// 	// }

// 	if err := ensureDirExists(storageTrie_proofDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}
// 	if err := ensureDirExists(storageTrie_prevBlockDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}
// 	if err := ensureDirExists(storageTrie_verionlistDBPath); err != nil {
// 		log.Fatalf("Failed to ensure directory exists: %v", err)
// 	}

// 	storageTrie_proofDB, err := rawdb.NewPebbleDBDatabase(storageTrie_proofDBPath, 30720, 200, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", storageTrie_proofDBPath, err)
// 	}
// 	defer storageTrie_proofDB.Close()

// 	storageTrie_prevBlockDB, err := rawdb.NewPebbleDBDatabase(storageTrie_prevBlockDBPath, 10240, 200, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", storageTrie_prevBlockDBPath, err)
// 	}
// 	defer storageTrie_prevBlockDB.Close()

// 	storageTrie_versionlistDB, err := rawdb.NewPebbleDBDatabase(storageTrie_verionlistDBPath, 10240, 200, "", false, false)
// 	if err != nil {
// 		log.Fatalf("Failed to open database at %v: %v", storageTrie_verionlistDBPath, err)
// 	}
// 	defer storageTrie_versionlistDB.Close()

// 	// stateTrie_memory_pool
// 	stateTrie_memory_pool := NewMyMemoryPool(100000, 100000, stateTrie_proofDB, stateTrie_versionlistDB)
// 	// storageTrie_memory_pool
// 	storageTrie_memory_pool := NewMyMemoryPool(100000, 100000, storageTrie_proofDB, storageTrie_versionlistDB)

// 	metrics := GenPathStore_Metrics{}

// 	// contract_file_path := "/home/cxa/code/geth/state_trie_traversal/test_hash/range_storage_query/contract_blk_6w_cnt_100.txt"
// 	// contract_file, err := os.Open(contract_file_path)
// 	// if err != nil {
// 	// 	log.Fatalf("Failed to open contract file: %v", err)
// 	// }
// 	// defer contract_file.Close()

// 	// var token string
// 	// for {
// 	// 	_, err := fmt.Fscanln(contract_file, &token)
// 	// 	if err != nil {
// 	// 		break
// 	// 	}
// 	// 	// token = addr,blocknumber\n
// 	// 	token = strings.Trim(token, "\n")
// 	// 	tokens := strings.Split(token, ",")

// 	// 	// 去掉"0x"并将其转换为common.Address
// 	// 	address := common.HexToAddress(tokens[0])

// 	// 	// read versionlist
// 	// 	versionList := stateTrie_memory_pool.GetVersionList(trie.AddressToStateHexNibbles(address))
// 	// 	if versionList == nil {
// 	// 		// fmt.Printf("version list is nil\n")
// 	// 		continue
// 	// 	}
// 	// 	versions, _ := versionList.GetBoundingVersions(startBlockNumber, endBlockNumber)

// 	// 	fmt.Printf("Read contract %s\n", address.Hex())
// 	// 	fmt.Printf("version len = %v\n", len(versions))

// 	// }
// 	// return

// 	accountHex := trie.AddressToStateHexNibbles(contractAddr)
// 	// read versionlist
// 	versionList := stateTrie_memory_pool.GetVersionList(accountHex)
// 	if versionList == nil {
// 		log.Fatalf("version list is nil\n")
// 	}
// 	versions, _ := versionList.GetBoundingVersions(startBlockNumber, endBlockNumber)
// 	fmt.Printf("version len = %v\n", len(versions))

// 	for _, blockNumber := range versions {
// 		// fmt.Printf("1 block %d\n", blockNumber)

// 		blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
// 		selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
// 		if selected_block == nil {
// 			log.Fatalf("Failed to read block %v", blockNumber)
// 		}

// 		// state trie
// 		config := triedb.HashDefaults
// 		triedb := triedb.NewDatabase(oldDB, config)
// 		state_trie, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
// 		if err != nil {
// 			log.Fatalf("new state trie: %s", err)
// 		}

// 		// storage trie
// 		stateAccount, err := state_trie.GetAccount(contractAddr)
// 		if err != nil {
// 			log.Fatalf("Failed to get account: %v", err)
// 		}
// 		// fmt.Printf("2 block %d\n", blockNumber)
// 		if stateAccount != nil {
// 			storage_root := stateAccount.Root
// 			// fmt.Printf("3 block %d, root=%s\n", blockNumber, storage_root.Hex())
// 			if storage_root != (common.Hash{}) && storage_root != types.EmptyRootHash {
// 				metrics.TotalContractNum += 1

// 				// read contract storage
// 				block_state_root := selected_block.Root()
// 				contractAddr := contractAddr
// 				storage_trie_id := trie.StorageTrieID(block_state_root, crypto.Keccak256Hash(contractAddr.Bytes()), storage_root)
// 				storage_trie, err := trie.NewStateTrie(storage_trie_id, triedb)
// 				if err != nil {
// 					log.Fatalf("open storage trie error: %s", err)
// 				}

// 				// only slot 0
// 				storage_key_int := make([]int64, 0)
// 				storage_key_int = append(storage_key_int, 0)
// 				storage_keys := make([]common.Hash, 0)
// 				for _, key_int := range storage_key_int {
// 					key := common.BigToHash(big.NewInt(key_int))
// 					storage_keys = append(storage_keys, key)
// 				}
// 				for _, key := range storage_keys {
// 					storage_keyBytes := crypto.Keccak256(key.Bytes())
// 					storage_keyHex := trie.KeybytesToHex(storage_keyBytes)
// 					storage_iter, err := storage_trie.NodeIterator(storage_keyBytes)
// 					if err != nil {
// 						log.Fatalf("Failed to create storage iterator: %v", err)
// 					}
// 					for storage_iter.Next(true) {
// 						if storage_iter.Leaf() {
// 							currentPath := storage_iter.Path()

// 							if !bytes.Equal(storage_keyHex, currentPath) {
// 								log.Printf("PATH MISMATCH DETAILS:")
// 								log.Printf("  Expected: % 02x (len=%d)", storage_keyHex, len(storage_keyHex))
// 								log.Printf("  Received: % 02x (len=%d)", currentPath, len(currentPath))
// 								break
// 							}

// 							metrics.TotalContractNum += 1 // only slot 0

// 							// fmt.Printf("block %d, contract %s\n", blockNumber, contractAddr.Hex())

// 							// for one storage slot, get proof
// 							// todo: sepearte storage trie and state trie db
// 							// for storage trie, create prevBlockTrieDB, proofDB
// 							storageProof := storage_iter.MyLeafProof_gen_path_store(storageTrie_prevBlockDB, blockNumber, baseBlockNumber)
// 							// write to new storage trie db
// 							// key = contract address + storageKeyBytes + blkNumber
// 							// todo: replace accountHex with contract account address/contract account keybytes
// 							storageTrie_memory_pool.AppendVersionList(accountHex, blockNumber)
// 							storageTrie_memory_pool.PutStorageSlot(accountHex, blockNumber, storage_keyBytes, storageProof)
// 							break
// 						}
// 					}
// 				}
// 			}
// 		}
// 	}

// 	metrics.TotalAccountNum += len(storageTrie_memory_pool.StateProofs)
// 	// stateTrie_memory_pool.Force_Flush()
// 	storageTrie_memory_pool.Force_Flush()

// 	if metrics.TotalContractNum > 0 {
// 		metrics.AvgStorageSlotNum_of_Contracts = float64(metrics.StorageSlotNum_of_all_Contracts) / float64(metrics.TotalContractNum)
// 	} else {
// 		metrics.AvgStorageSlotNum_of_Contracts = 0
// 	}
// 	contract_portion := float64(0)
// 	if metrics.TotalAccountNum > 0 {
// 		contract_portion = float64(metrics.TotalContractNum) / float64(metrics.TotalAccountNum)
// 	}
// 	fmt.Printf("total account num: %d, contract num: %d (%.2f%%), total slot num %d, avg slot num %.2f \n", metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion*100, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)
// 	log.Printf("total account num: %d, contract num: %d (%.2f%%), total slot num %d, avg slot num %.2f \n", metrics.TotalAccountNum, metrics.TotalContractNum, contract_portion*100, metrics.StorageSlotNum_of_all_Contracts, metrics.AvgStorageSlotNum_of_Contracts)

// }
func Start_gen_path_store_leveldb_with_storageTrie(chainDataPath string,
	myStoreDir string, startBlockNumber uint64, endBlockNumber uint64, baseBlockNumber uint64) {
	log.Printf("Start generating path store from block %d to %d, baseBlock=%d\n", startBlockNumber, endBlockNumber, baseBlockNumber)

	// oldDB, err := rawdb.NewLevelDBDatabase(chainDataPath, 10240, 2000, "", true)
	ancientPath := filepath.Join(chainDataPath, "ancient")
	oldDB, err := rawdb.Open(rawdb.OpenOptions{
		Type:              "leveldb",
		Directory:         chainDataPath,
		AncientsDirectory: ancientPath,
		Cache:             40960, // 40GB
		Handles:           500,
		Namespace:         "",
		ReadOnly:          true,
		Ephemeral:         false,
	})
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer oldDB.Close()

	// state trie
	stateTrie_proofDBPath := myStoreDir + "/stateTrie_proof_path_store"
	stateTrie_prevBlockDBPath := myStoreDir + "/stateTrie_prevBlock_store"
	stateTrie_verionlistDBPath := myStoreDir + "/stateTrie_versionlist_store"
	if err := ensureDirExists(stateTrie_proofDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(stateTrie_prevBlockDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(stateTrie_verionlistDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}

	stateTrie_proofDB, err := rawdb.NewPebbleDBDatabase(stateTrie_proofDBPath, 30720, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_proofDBPath, err)
	}
	defer stateTrie_proofDB.Close()

	stateTrie_prevBlockDB, err := rawdb.NewPebbleDBDatabase(stateTrie_prevBlockDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_prevBlockDBPath, err)
	}
	defer stateTrie_prevBlockDB.Close()

	stateTrie_versionlistDB, err := rawdb.NewPebbleDBDatabase(stateTrie_verionlistDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_verionlistDBPath, err)
	}
	defer stateTrie_versionlistDB.Close()

	// storage trie
	storageTrie_proofDBPath := myStoreDir + "/storageTrie_proof_path_store"
	storageTrie_prevBlockDBPath := myStoreDir + "/storageTrie_prevBlock_store"
	storageTrie_verionlistDBPath := myStoreDir + "/storageTrie_versionlist_store"
	if err := ensureDirExists(storageTrie_proofDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(storageTrie_prevBlockDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(storageTrie_verionlistDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}

	storageTrie_proofDB, err := rawdb.NewPebbleDBDatabase(storageTrie_proofDBPath, 30720, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", storageTrie_proofDBPath, err)
	}
	defer storageTrie_proofDB.Close()

	storageTrie_prevBlockDB, err := rawdb.NewPebbleDBDatabase(storageTrie_prevBlockDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", storageTrie_prevBlockDBPath, err)
	}
	defer storageTrie_prevBlockDB.Close()

	storageTrie_versionlistDB, err := rawdb.NewPebbleDBDatabase(storageTrie_verionlistDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", storageTrie_verionlistDBPath, err)
	}
	defer storageTrie_versionlistDB.Close()

	Start_gen_path_store_with_storageTrie(oldDB,
		stateTrie_proofDB, stateTrie_prevBlockDB, stateTrie_versionlistDB,
		storageTrie_proofDB, storageTrie_prevBlockDB, storageTrie_versionlistDB,
		startBlockNumber, endBlockNumber, baseBlockNumber)
}

// storageFlag: 0, only stateTrie; 1, only storageTrie; 2, both stateTrie and storageTrie
func Start_gen_path_store_leveldb(chainDataPath string,
	myStoreDir string, startBlockNumber uint64, endBlockNumber uint64, baseBlockNumber uint64,
	storageFlag int) {
	log.Printf("Start generating path store from block %d to %d, baseBlock=%d\n", startBlockNumber, endBlockNumber, baseBlockNumber)

	// oldDB, err := rawdb.NewLevelDBDatabase(chainDataPath, 10240, 2000, "", true)
	ancientPath := filepath.Join(chainDataPath, "ancient")
	oldDB, err := rawdb.Open(rawdb.OpenOptions{
		Type:              "leveldb",
		Directory:         chainDataPath,
		AncientsDirectory: ancientPath,
		Cache:             40960, // 40GB
		Handles:           500,
		Namespace:         "",
		ReadOnly:          true,
		Ephemeral:         false,
	})
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", chainDataPath, err)
	}
	defer oldDB.Close()

	// state trie
	stateTrie_proofDBPath := myStoreDir + "/stateTrie_proof_path_store"
	stateTrie_prevBlockDBPath := myStoreDir + "/stateTrie_prevBlock_store"
	stateTrie_verionlistDBPath := myStoreDir + "/stateTrie_versionlist_store"
	if err := ensureDirExists(stateTrie_proofDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(stateTrie_prevBlockDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(stateTrie_verionlistDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}

	stateTrie_proofDB, err := rawdb.NewPebbleDBDatabase(stateTrie_proofDBPath, 30720, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_proofDBPath, err)
	}
	defer stateTrie_proofDB.Close()

	stateTrie_prevBlockDB, err := rawdb.NewPebbleDBDatabase(stateTrie_prevBlockDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_prevBlockDBPath, err)
	}
	defer stateTrie_prevBlockDB.Close()

	stateTrie_versionlistDB, err := rawdb.NewPebbleDBDatabase(stateTrie_verionlistDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", stateTrie_verionlistDBPath, err)
	}
	defer stateTrie_versionlistDB.Close()

	// storage trie
	storageTrie_proofDBPath := myStoreDir + "/storageTrie_proof_path_store"
	storageTrie_prevBlockDBPath := myStoreDir + "/storageTrie_prevBlock_store"
	storageTrie_verionlistDBPath := myStoreDir + "/storageTrie_versionlist_store"
	if err := ensureDirExists(storageTrie_proofDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(storageTrie_prevBlockDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	if err := ensureDirExists(storageTrie_verionlistDBPath); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}

	storageTrie_proofDB, err := rawdb.NewPebbleDBDatabase(storageTrie_proofDBPath, 30720, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", storageTrie_proofDBPath, err)
	}
	defer storageTrie_proofDB.Close()

	storageTrie_prevBlockDB, err := rawdb.NewPebbleDBDatabase(storageTrie_prevBlockDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", storageTrie_prevBlockDBPath, err)
	}
	defer storageTrie_prevBlockDB.Close()

	storageTrie_versionlistDB, err := rawdb.NewPebbleDBDatabase(storageTrie_verionlistDBPath, 10240, 200, "", false, false)
	if err != nil {
		log.Fatalf("Failed to open database at %v: %v", storageTrie_verionlistDBPath, err)
	}
	defer storageTrie_versionlistDB.Close()

	Start_gen_path_store(oldDB,
		stateTrie_proofDB, stateTrie_prevBlockDB, stateTrie_versionlistDB,
		storageTrie_proofDB, storageTrie_prevBlockDB, storageTrie_versionlistDB,
		startBlockNumber, endBlockNumber, baseBlockNumber, storageFlag)
}

// decodeHash parses a hex-encoded 32-byte hash. The input may optionally
// be prefixed by 0x and can have a byte length up to 32.
func decodeHash(s string) (h common.Hash, inputLength int, err error) {
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		s = s[2:]
	}
	if (len(s) & 1) > 0 {
		s = "0" + s
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return common.Hash{}, 0, errors.New("hex string invalid")
	}
	if len(b) > 32 {
		return common.Hash{}, len(b), errors.New("hex string too long, want at most 32 bytes")
	}
	return common.BytesToHash(b), len(b), nil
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

func Read_contract_storage_leveldb(chainDataPath string, blockNumber uint64, contractAddr common.Address) {
	// oldDB, err := rawdb.NewLevelDBDatabase(chainDataPath, 10240, 2000, "", true)
	ancientPath := filepath.Join(chainDataPath, "ancient")
	oldDB, err := rawdb.Open(rawdb.OpenOptions{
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
	defer oldDB.Close()

	blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
	selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
	if selected_block == nil {
		log.Fatalf("Failed to read block %v", blockNumber)
	}

	// state trie
	config := triedb.HashDefaults
	triedb := triedb.NewDatabase(oldDB, config)
	state_trie, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}

	accountState, _ := state_trie.GetAccount(contractAddr)
	contract_storage_root := accountState.Root
	contract_code_hash := accountState.CodeHash
	contract_balance := accountState.Balance
	contract_nonce := accountState.Nonce
	// fmt.Printf("Block %d, contract %s, storage key %s, value %x\n", blockNumber, contractAddr.Hex(), storage_key.Hex(), val)
	// fmt.Printf("Block %d, contract %s, storage key %s, value %x, storage root %s, code hash %s, balance %s, nonce %s\n", blockNumber, contractAddr.Hex(), storage_key.Hex(), val, contract_storage_root.Hex(), contract_code_hash, contract_balance.String(), contract_nonce.String())
	fmt.Printf("Block %d \n", blockNumber)
	fmt.Printf("contract %s \n", contractAddr.Hex())
	fmt.Printf("balance %s \n", contract_balance.String())
	fmt.Printf("nonce %d\n", contract_nonce)
	fmt.Printf("storage root %s \n", contract_storage_root.Hex())
	fmt.Printf("code hash 0x%x \n", contract_code_hash)

	// 好像都是types.EmptyRootHash， 第一个条件common.Hash{} 似乎没有用
	if contract_storage_root == (common.Hash{}) || contract_storage_root == types.EmptyRootHash {
		fmt.Printf("No storage root, not a contract\n")
		return
	}

	// storage trie
	block_state_root := selected_block.Root()
	storage_trie_id := trie.StorageTrieID(block_state_root, crypto.Keccak256Hash(contractAddr.Bytes()), contract_storage_root)
	storage_trie, err := trie.NewStateTrie(storage_trie_id, triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}
	// read storage slot
	storage_key_str := "0x0"
	storage_key, _, _ := decodeHash(storage_key_str)
	// compare bytes, storage_key == common.BigToHash(big.NewInt(0))
	if storage_key != common.BigToHash(big.NewInt(0)) {
		log.Default().Printf("storage key not match: %v, %v", storage_key, common.BigToHash(big.NewInt(0)))
	}
	key1_v1 := common.BigToHash(big.NewInt(1))
	key1_v2, _, _ := decodeHash("0x1")
	if key1_v1 != key1_v2 {
		log.Default().Printf("storage key not match: %v, %v", key1_v1, key1_v2)
	}
	key2_v1 := common.BigToHash(big.NewInt(2))
	key2_v2, _, _ := decodeHash("0x2")
	if key2_v1 != key2_v2 {
		log.Default().Printf("storage key not match: %v, %v", key2_v1, key2_v2)
	}

	val, err := storage_trie.GetStorage(contractAddr, storage_key.Bytes())
	if err != nil {
		log.Fatalf("Failed to get storage slot: %v", err)
	}
	fmt.Printf("storage key %s, \n", storage_key.Hex())
	fmt.Printf("value %x \n", val)

	// all_storage_slots, err := storage_trie.MyTraverseStorageTrie()
	// if err != nil {
	// 	log.Fatalf("Failed to traverse storage trie: %v", err)
	// }
	// fmt.Printf("All storage slots:\n")
	// for keyStr, value := range all_storage_slots {
	// 	keybytes := []byte(keyStr)
	// 	fmt.Printf("hashed key %x, value %x\n", keybytes, value)
	// }

	// read all storage slots keys
	// all_storage_keys, err := storage_trie.MyTraverseStorageTrieKeys()
	// if err != nil {
	// 	log.Fatalf("Failed to traverse storage trie: %v", err)
	// }
	// fmt.Printf("storage slot num:\n")

}

func Analyse_contract_storage_trie_leveldb(chainDataPath string, blockNumber uint64, contractAddr common.Address, histStorageTriesNumSlots *histogram.Histogram[int64]) {
	// oldDB, err := rawdb.NewLevelDBDatabase(chainDataPath, 10240, 2000, "", true)
	ancientPath := filepath.Join(chainDataPath, "ancient")
	oldDB, err := rawdb.Open(rawdb.OpenOptions{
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
	defer oldDB.Close()

	blockHash := rawdb.ReadCanonicalHash(oldDB, blockNumber)
	selected_block := rawdb.ReadBlock(oldDB, blockHash, blockNumber)
	if selected_block == nil {
		log.Fatalf("Failed to read block %v", blockNumber)
	}

	// state trie
	config := triedb.HashDefaults
	triedb := triedb.NewDatabase(oldDB, config)
	state_trie, err := trie.NewStateTrie(trie.StateTrieID(selected_block.Root()), triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}

	accountState, _ := state_trie.GetAccount(contractAddr)
	if accountState == nil {
		fmt.Printf("No account state, not a contract\n")
		return
	}
	contract_storage_root := accountState.Root

	// 好像都是types.EmptyRootHash， 第一个条件common.Hash{} 似乎没有用
	if contract_storage_root == (common.Hash{}) || contract_storage_root == types.EmptyRootHash {
		fmt.Printf("No storage root, not a contract\n")
		return
	}

	fmt.Printf("Block %d , account %s \n", blockNumber, contractAddr.Hex())

	// storage trie
	block_state_root := selected_block.Root()
	storage_trie_id := trie.StorageTrieID(block_state_root, crypto.Keccak256Hash(contractAddr.Bytes()), contract_storage_root)
	storage_trie, err := trie.NewStateTrie(storage_trie_id, triedb)
	if err != nil {
		log.Fatalf("new state trie: %s", err)
	}

	// Histograms for Storage Tries.
	histStorageTrieDepths := histogram.New[int]("Storage Trie - Depths")
	// histStorageTriePathTypes := histogram.New[int]("Storage Trie - Path types")

	iter, _ := storage_trie.NodeIterator(nil)
	leafNodes := 0
	for iter.Next(true) {
		if iter.Leaf() {
			leafNodes++
			pathNodeTypes := iter.Stack()
			histStorageTrieDepths.Observe(len(pathNodeTypes) - 1)
			// histStorageTriePathTypes.Observe(toShortPathTypes(pathNodeTypes))
		}
	}
	histStorageTrieDepths.Print(os.Stdout)
	// histStorageTriePathTypes.Print(os.Stdout)
	fmt.Println()
	fmt.Printf("-----\n\n")

	histStorageTriesNumSlots.Observe(int64(leafNodes))

	// Persist .csv.
	dir_path := "/home/cxa/code/geth/state_trie_traversal/statistics/contract_storage_trie"
	if err := ensureDirExists(dir_path); err != nil {
		log.Fatalf("Failed to ensure directory exists: %v", err)
	}
	depth_file_path := filepath.Join(dir_path, fmt.Sprintf("%s_%d_depths.csv", contractAddr.Hex(), blockNumber))
	histStorageTrieDepths.ToCSV(depth_file_path)
	// histStorageTriePathTypes.ToCSV("_pathtypes.csv")

}
