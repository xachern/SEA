package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"math/big"
	"myeth/histogram"
	"myeth/src/columnStore"
	"myeth/src/store"
	"os"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	// 获取命令行参数
	// args := os.Args
	// startBlockNumStr := args[1]
	// startBlockNum, err := strconv.ParseUint(startBlockNumStr, 10, 64)
	// if err != nil {
	// 	log.Fatalf("Failed to parse startBlockNum: %v", err)
	// }

	log_file, err := os.Create("log.txt")
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer log_file.Close()
	log.SetOutput(log_file)

	test_generate_path_store()

	// test_point_state_query_geth()
	// test_point_state_query_path_store()

	// test_range_state_query_path_store()
	// test_range_state_query_path_store_wo_versionlist()
	// test_range_query_geth_versionlist()
	// test_range_query_state_geth_naive()
	// test_range_state_query_path_store2_diff_start()

	// test_range_query_state_geth_naive_motivation_expr(startBlockNum)
	// test_query_txn_geth_naive_motivation_expr()

	// test_point_storage_query_geth()
	// test_point_storage_query_path_store()

	// test_range_storage_query_geth()
	// test_range_storage_query_path_store()

	// test_scan_tx_by_block_2m_pebbeldb_geth_naive()
	// test_scan_tx_by_account_block_2m_pebbeldb_geth()

	// test_build_dataset_geth()
	// test_build_dataset_ours()

	// print_state_statistics(startBlockNum)
	// check_geth_statedb()

	// check_contract_storage()
	// check_contract_storage_slot()
}

func check_contract_storage() {
	chainDataPath := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/chaindata"
	blockNumber := uint64(60003)
	contractAddrHex := "0x109C4f2CCc82C4d77Bde15F306707320294Aea3F"
	contractAddr := common.HexToAddress(contractAddrHex)
	store.Read_contract_storage_leveldb(chainDataPath, blockNumber, contractAddr)

	// check EOA account
	blockNum := uint64(225045)
	addr := "0x1DCb8d1F0FCc8CbC8C2d76528E877F915e299fbE"
	account := common.HexToAddress(addr)
	store.Read_contract_storage_leveldb(chainDataPath, blockNum, account)
}

// slot num, storage trie depth
func check_contract_storage_slot() {
	chainDataPath := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/chaindata"

	// for all contracts
	histStorageTriesNumSlots := histogram.New[int64]("Storage Trie - Number of used slots")

	// input file format
	// address,createdBlockNumber
	// 0xc669eaad75042be84daaf9b461b0e868b9ac1871,47205
	csvPath := "/home/cxa/code/geth/state_trie_traversal/statistics/0to999999_contract.csv"
	// csvPath := "/home/cxa/code/geth/state_trie_traversal/statistics/contract_test_file.csv"
	file, err := os.Open(csvPath)
	if err != nil {
		log.Fatalf("cannot open csv: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	rows, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("读取CSV失败: %v", err)
	}

	for i, row := range rows {
		if i == 0 {
			continue // 跳过标题行
		}
		if len(row) < 1 {
			log.Fatalf("CSV文件第%d行格式错误", i+1)
		}
		contractAddrStr := row[0]
		contractAddr := common.HexToAddress(contractAddrStr)
		blockNumber, err := strconv.ParseUint(row[1], 10, 64)
		if err != nil {
			log.Fatalf("Failed to parse block number: %v", err)
		}
		store.Analyse_contract_storage_trie_leveldb(chainDataPath, blockNumber, contractAddr, histStorageTriesNumSlots)
	}

	fmt.Println()
	fmt.Println("----")
	histStorageTriesNumSlots.Print(os.Stdout)
	// histStorageTriePathTypes.Print(os.Stdout)
	fmt.Println()

	// Persist .csv.
	file_path := "slot_nums.csv"
	histStorageTriesNumSlots.ToCSV(file_path)
}

func check_geth_statedb() {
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

	blockNumBigInt := new(big.Int).SetUint64(225045)
	addr := "0x1DCb8d1F0FCc8CbC8C2d76528E877F915e299fbE"
	account := common.HexToAddress(addr)
	proof_result, err := client.GetProof(context.Background(), account, nil, blockNumBigInt)
	if err != nil {
		log.Fatalf("Failed to get proof: %v", err)
	}
	fmt.Printf("proof balance: %v\n", proof_result.Balance)
	fmt.Printf("proof account: %v\n", proof_result.AccountProof)

	// check contract storage
}

// first start geth ipc
// only query changed account
func test_point_state_query_geth() {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	ipc_path := base_dir + "/geth.ipc"

	var query_file_path string
	var output_file_path string
	query_type := 2 // 1: ancient, 2: recent
	cnt_type := "100"
	query_file_base_dir := "../test_hash/point_query_ancient_800000_recent_1200000_end_1370000_cnt_" + cnt_type + "/"
	if query_type == 1 {
		query_file_path = query_file_base_dir + "ancient_query.txt"
		output_file_path = query_file_base_dir + "ancient_geth.txt"
	} else {
		query_file_path = query_file_base_dir + "recent_query.txt"
		output_file_path = query_file_base_dir + "recent_geth.txt"
	}

	point_query_state_geth(ipc_path, query_file_path, output_file_path)
	fmt.Printf("output file: %v\n", output_file_path)
}

func test_point_storage_query_geth() {
	// 打开现有文件,不存在则报错
	f, err := os.OpenFile(store.Contract_address_file, os.O_RDONLY, 0)
	if err != nil {
		log.Fatalf("打开合约地址文件失败: %v", err)
	}
	store.Contract_address_file_handler = f

	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	ipc_path := base_dir + "/geth.ipc"

	query_file_path := store.Contract_address_file
	output_file_path := store.Contract_address_dir + "/geth.txt"

	point_query_storage_geth(ipc_path, query_file_path, output_file_path)
	fmt.Printf("output file: %v\n", output_file_path)
}

func test_range_storage_query_geth() {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	ipc_path := base_dir + "/geth.ipc"

	test_dir := "/home/cxa/code/geth/state_trie_traversal/test_hash/range_storage_query"
	query_file_path := test_dir + "/contract_blk_6w_cnt_100.txt"
	output_file_path := test_dir + "/100_monthly_geth.txt"

	startBlock := uint64(50000)
	endBlock := uint64(50000 + 216000)

	// query_file_path := test_dir + "/contract_blk_60003_cnt_1.txt"
	// output_file_path := test_dir + "/test_geth.txt"

	// // 1: weekly, 50400 block; 2: monthly, 216,000 block
	// startBlock := uint64(60003)
	// endBlock := uint64(60003 + 50400)

	range_query_storage_geth(ipc_path, query_file_path, output_file_path, startBlock, endBlock)
	fmt.Printf("output file: %v\n", output_file_path)
}

// generate path store: current available data [block 1912208, block 2002207]
// only store changed account
func test_generate_path_store() {
	// startBlockNumber := uint64(1990000 - 3)
	// endBlockNumber := uint64(2000000 + 3)

	baseBlockNumber := uint64(0) // base snapshot, default is 0, set as the first block number
	startBlockNumber := uint64(400000)
	endBlockNumber := uint64(2400000)

	// 每次运行创建新文件（如果已存在则清空）
	store.Contract_address_file_handler, _ = os.OpenFile(
		store.Contract_address_file,
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC, // 添加 TRUNC 标志
		0644,
	)
	// [1914069,2005213]
	// base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb"
	// [0, 2469337]
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"

	// base_dir := "/media/cxa/4T_ETH/eth/eth_1m_leveldb"
	chaindata_path := base_dir + "/geth/chaindata"

	// state trie + storage trie
	// dir_for_path_store := base_dir + "/geth/currrent_path_store"

	// {
	// 	dir_for_path_store := base_dir + "/geth/with_storageTrie"
	// 	// os delete directory for testing
	// 	err := os.RemoveAll(dir_for_path_store)
	// 	if err != nil {
	// 		fmt.Printf("Error deleting directory: %v\n", err)
	// 	}

	// 	// storageFlag: 0, only stateTrie; 1, only storageTrie; 2, both stateTrie and storageTrie
	// 	storageFlag := 2
	// 	store.Start_gen_path_store_leveldb(chaindata_path, dir_for_path_store, startBlockNumber, endBlockNumber, baseBlockNumber, storageFlag)
	// }

	// {
	// 	dir_for_path_store := base_dir + "/geth/mixed_storage"
	// 	// os delete directory for testing
	// 	err := os.RemoveAll(dir_for_path_store)
	// 	if err != nil {
	// 		fmt.Printf("Error deleting directory: %v\n", err)
	// 	}

	// 	store.Start_gen_path_store_leveldb_with_storageTrie(chaindata_path, dir_for_path_store, startBlockNumber, endBlockNumber, baseBlockNumber)
	// }

	{
		// dir_for_path_store := base_dir + "/geth/pure_state_trie"
		dir_for_path_store := base_dir + "/geth/test"

		// os delete directory for testing
		err := os.RemoveAll(dir_for_path_store)
		if err != nil {
			fmt.Printf("Error deleting directory: %v\n", err)
		}
		store.Start_gen_path_store_leveldb_only_stateTrie(chaindata_path, dir_for_path_store, startBlockNumber, endBlockNumber, baseBlockNumber)

		// test_dir := "/home/cxa/code/geth/state_trie_traversal/test_hash/range_storage_query"
		// contract_file_path := test_dir + "/contract_blk_6w_cnt_100.txt"
		// query_file, err := os.Open(contract_file_path)
		// if err != nil {
		// 	log.Fatalf("Failed to open file: %v", err)
		// }
		// defer query_file.Close()

		// var token string
		// var addrs []common.Address
		// for {
		// 	_, err := fmt.Fscanln(query_file, &token)
		// 	if err != nil {
		// 		break
		// 	}
		// 	// token = addr\n
		// 	token = strings.Trim(token, "\n")
		// 	// 去掉"0x"并将其转换为common.Address
		// 	address := common.HexToAddress(token)
		// 	addrs = append(addrs, address)
		// }
		// fmt.Printf("Read %d addresses\n", len(addrs))

		// for _, contract := range addrs {
		// 	store.Append_StorageTrie_for_contract(chaindata_path, dir_for_path_store, startBlockNumber, endBlockNumber, baseBlockNumber, contract)
		// }

		// contract := common.HexToAddress("0xBAA54d6E90c3F4d7Ebec11bD180134C7eD8eBb52")
		// store.Append_StorageTrie_for_contract(chaindata_path, dir_for_path_store, startBlockNumber, endBlockNumber, baseBlockNumber, contract)
	}
}

func test_point_state_query_path_store() {
	// base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb"
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	// chaindata_path := base_dir + "/geth/chaindata"

	dir_for_path_store := base_dir + "/geth/currrent_path_store"
	proofdb_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	// query_file_path := "../test_hash/random_query_1990000_2000000.txt"
	var query_file_path string
	var output_file_path string
	query_type := 1 // 1: ancient, 2: recent
	cnt_type := "100"
	query_file_base_dir := "../test_hash/point_query_ancient_800000_recent_1200000_end_1370000_cnt_" + cnt_type + "/"
	if query_type == 1 {
		query_file_path = query_file_base_dir + "ancient_query.txt"
		output_file_path = query_file_base_dir + "ancient_ours.txt"
	} else {
		query_file_path = query_file_base_dir + "recent_query.txt"
		output_file_path = query_file_base_dir + "recent_ours.txt"
	}
	// query_file := "../test_hash/point_query_ancient_800000_recent_1200000_end_1370000_cnt_100/ancient_query.txt"
	// output_file_path := "../test_hash/point_query_ancient_800000_recent_1200000_end_1370000_cnt_100/ancient_ours.txt"

	store.Start_point_state_query_proof_from_path_store_leveldb(
		proofdb_path, verionlist_db_path, prev_block_triedb_path,
		query_file_path, output_file_path)
	fmt.Printf("output file: %v\n", output_file_path)
}

func test_range_storage_query_path_store() {
	// base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	base_dir := "/media/cxa/4T_ETH/eth/eth_1m_leveldb"
	chaindata_path := base_dir + "/geth/chaindata"

	dir_for_path_store := base_dir + "/geth/pure_state_trie"

	// state trie
	stateTrie_proofDBPath := dir_for_path_store + "/stateTrie_proof_path_store"
	stateTrie_verionlistDBPath := dir_for_path_store + "/stateTrie_versionlist_store"

	// storage trie
	storageTrie_proofDBPath := dir_for_path_store + "/storageTrie_proof_path_store"
	storageTrie_verionlistDBPath := dir_for_path_store + "/storageTrie_versionlist_store"

	test_dir := "/home/cxa/code/geth/state_trie_traversal/test_hash/range_storage_query"
	query_file_path := test_dir + "/contract_blk_6w_cnt_100.txt"
	output_file_path := test_dir + "/1_weekly_ours.txt"
	startBlock := uint64(50000)
	endBlock := uint64(50000 + 50400)

	// query_file_path := test_dir + "/contract_blk_5w_cnt_1.txt"
	// output_file_path := test_dir + "/1_monthly_ours.txt"
	// startBlock := uint64(50000)
	// endBlock := uint64(50000 + 216000)

	store.Start_range_storage_query_from_path_store_leveldb(chaindata_path,
		stateTrie_proofDBPath, stateTrie_verionlistDBPath,
		storageTrie_proofDBPath, storageTrie_verionlistDBPath,
		query_file_path, output_file_path, startBlock, endBlock)

	fmt.Printf("output file: %v\n", output_file_path)
}
func test_point_storage_query_path_store() {
	// 打开现有文件,不存在则报错
	f, err := os.OpenFile(store.Contract_address_file, os.O_RDONLY, 0)
	if err != nil {
		log.Fatalf("打开合约地址文件失败: %v", err)
	}
	store.Contract_address_file_handler = f

	// base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	base_dir := "/media/cxa/4T_ETH/eth/eth_1m_leveldb"

	dir_for_path_store := base_dir + "/geth/with_storageTrie"

	// state trie
	// stateTrie_proofDBPath := myStoreDir + "/stateTrie_proof_path_store"
	// stateTrie_verionlistDBPath := myStoreDir + "/stateTrie_versionlist_store"

	// storage trie
	storageTrie_proofDBPath := dir_for_path_store + "/storageTrie_proof_path_store"
	storageTrie_verionlistDBPath := dir_for_path_store + "/storageTrie_versionlist_store"

	query_file_path := store.Contract_address_file
	output_file_path := store.Contract_address_dir + "/ours.txt"

	store.Start_point_storage_query_from_path_store_leveldb(
		storageTrie_proofDBPath, storageTrie_verionlistDBPath,
		query_file_path, output_file_path)
	fmt.Printf("output file: %v\n", output_file_path)
}

func test_range_query_geth_versionlist() {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	ipc_path := base_dir + "/geth.ipc"

	dir_for_path_store := base_dir + "/geth/currrent_path_store"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	// path store only before 160w
	// weekyl report: 1000000, 1050000
	var startBlockNum uint64
	var endBlockNum uint64

	var query_file_path string
	var output_file_path string

	var range_type_str string

	account_types := []int{1, 2, 3} // 1: cold, 2: medium, 3: hot
	range_types := []int{1, 2}      // 1: weekly, 5w block; 2: monthly, 216,000 block
	for _, range_type := range range_types {
		for _, account_type := range account_types {
			query_file_cnt := 100
			max_query_num := 1000

			if range_type == 2 {
				startBlockNum = uint64(1000000)
				endBlockNum = uint64(1216000)
				range_type_str = "monthly"
			} else {
				startBlockNum = uint64(1000000)
				endBlockNum = uint64(1050000)
				range_type_str = "weekly"
			}

			// query_file_path := "../test_hash/query_naive.txt"
			// // query_file := "../test_hash/range_query_100_addrs_1912208_1912212.txt"
			// output_file_path := "../test_hash/range_result_since_1912212_geth_version_50k.txt"

			query_file_base_dir := "../test_hash/range_query_end_800000_cnt_" + fmt.Sprintf("%d", query_file_cnt) + "/"
			if account_type == 3 {
				query_file_path = query_file_base_dir + "hot_account.txt"
				output_file_path = query_file_base_dir + "hot_" + range_type_str + "_geth_version.txt"
			} else if account_type == 2 {
				query_file_path = query_file_base_dir + "medium_account.txt"
				output_file_path = query_file_base_dir + "medium_" + range_type_str + "_geth_version.txt"
			} else {
				query_file_path = query_file_base_dir + "cold_account.txt"
				output_file_path = query_file_base_dir + "cold_" + range_type_str + "_geth_version.txt"
			}

			range_query_geth_with_versionlist(ipc_path, query_file_path, max_query_num, output_file_path, startBlockNum, endBlockNum, verionlist_db_path)
			fmt.Printf("output file: %v\n", output_file_path)
		}
	}
}
func test_range_query_state_geth_naive_motivation_expr(startBlockNum uint64) {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	ipc_path := base_dir + "/geth.ipc"

	// path store only before 160w
	// weekly report: 1000000, 1050000
	// startBlockNum = uint64(2000000)
	endBlockNum := startBlockNum + 100

	// var query_file_path string
	var output_file_path string

	// query_file_path = "../test_hash/motivation.txt"
	output_file_path = "../test_hash/motivation_state_geth.txt"
	range_query_state_geth_naive_motivation_expr(ipc_path, output_file_path, startBlockNum, endBlockNum)
	fmt.Printf("Output file: %v\n", output_file_path)
}

func test_query_txn_geth_naive_motivation_expr() {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	ipc_path := base_dir + "/geth.ipc"

	// path store only before 160w
	// weekly report: 1000000, 1050000
	startBlockNum := uint64(2000000)
	endBlockNum := uint64(2001000)

	// var query_file_path string
	output_file_path := "../test_hash/motivation_txn_geth.txt"

	query_file_path := "../test_hash/motivation_txn_query.txt"
	// account := "0xADD1b97948e1e8083B2806762B006197D9DABF2C"

	scan_tx_by_account_block_geth_motivation_expr(ipc_path, query_file_path, output_file_path, startBlockNum, endBlockNum)
	fmt.Printf("Output file: %v\n", output_file_path)
}

func test_range_query_state_geth_naive() {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	ipc_path := base_dir + "/geth.ipc"

	// path store only before 160w
	// weekyl report: 1000000, 1050000
	var startBlockNum uint64
	var endBlockNum uint64

	var query_file_path string
	var output_file_path string

	var range_type_str string

	// query_file_path := "../test_hash/query_naive.txt"
	// // query_file := "../test_hash/range_query_100_addrs_1912208_1912212.txt"
	// output_file_path := "../test_hash/range_result_since_1912212_geth_naive_50k.txt"

	account_types := []int{1, 2, 3} // 1: cold, 2: medium, 3: hot
	range_types := []int{1, 2}      // 1: weekly, 5w block; 2: monthly, 216,000 block
	for _, range_type := range range_types {
		for _, account_type := range account_types {
			query_file_cnt := 100
			max_query_num := 1000

			if range_type == 2 {
				startBlockNum = uint64(1000000)
				endBlockNum = uint64(1216000)
				range_type_str = "monthly"
			} else {
				startBlockNum = uint64(1000000)
				endBlockNum = uint64(1050000)
				range_type_str = "weekly"
			}

			// query_file_path := "../test_hash/query_naive.txt"
			// // query_file := "../test_hash/range_query_100_addrs_1912208_1912212.txt"
			// output_file_path := "../test_hash/range_result_since_1912212_geth_version_50k.txt"

			query_file_base_dir := "../test_hash/range_query_end_800000_cnt_" + fmt.Sprintf("%d", query_file_cnt) + "/"
			if account_type == 3 {
				// query_file_path = query_file_base_dir + "hot_account.txt"
				query_file_path = query_file_base_dir + "hot_account_10.txt"
				output_file_path = query_file_base_dir + "hot_" + range_type_str + "_geth_naive.txt"
			} else if account_type == 2 {
				// query_file_path = query_file_base_dir + "medium_account.txt"
				query_file_path = query_file_base_dir + "medium_account_10.txt"
				output_file_path = query_file_base_dir + "medium_" + range_type_str + "_geth_naive.txt"
			} else {
				// query_file_path = query_file_base_dir + "cold_account.txt"
				query_file_path = query_file_base_dir + "cold_account_10.txt"
				output_file_path = query_file_base_dir + "cold_" + range_type_str + "_geth_naive.txt"
			}
			range_query_state_geth_naive(ipc_path, query_file_path, max_query_num, output_file_path, startBlockNum, endBlockNum)
			fmt.Printf("Output file: %v\n", output_file_path)
		}
	}

}
func test_range_state_query_path_store() {
	// base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb"
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	chaindata_path := base_dir + "/geth/chaindata"

	// dir_for_path_store := base_dir + "/geth/currrent_path_store"
	dir_for_path_store := base_dir + "/geth/test"
	proofdb_path := dir_for_path_store + "/stateTrie_proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/stateTrie_prevBlock_store"
	verionlist_db_path := dir_for_path_store + "/stateTrie_versionlist_store"

	fmt.Printf("stateTrie_proofDBPath: %s\n", proofdb_path)

	var startBlockNum uint64
	var endBlockNum uint64

	var query_file_path string
	var output_file_path string

	var range_type_str string

	account_types := []int{1, 2, 3} // 1: cold, 2: medium, 3: hot
	range_types := []int{1, 2}      // 1: weekly, 5w block; 2: monthly, 216,000 block; 3: yearly, 2592000 block
	for _, range_type := range range_types {
		for _, account_type := range account_types {
			query_file_cnt := 100
			max_query_num := 1000

			if range_type == 2 {
				startBlockNum = uint64(1000000)
				endBlockNum = uint64(1216000)
				range_type_str = "monthly"
			} else if range_type == 3 {
				startBlockNum = uint64(500000)
				endBlockNum = uint64(2200000)
				range_type_str = "yearly"
			} else {
				startBlockNum = uint64(1000000)
				endBlockNum = uint64(1050000)
				range_type_str = "weekly"
			}

			query_file_base_dir := "../test_hash/range_query_end_800000_cnt_" + fmt.Sprintf("%d", query_file_cnt) + "/"
			if account_type == 3 {
				query_file_path = query_file_base_dir + "hot_account.txt"
				output_file_path = query_file_base_dir + "hot_" + range_type_str + "_ours.txt"
			} else if account_type == 2 {
				query_file_path = query_file_base_dir + "medium_account.txt"
				output_file_path = query_file_base_dir + "medium_" + range_type_str + "_ours.txt"
			} else {
				query_file_path = query_file_base_dir + "cold_account.txt"
				output_file_path = query_file_base_dir + "cold_" + range_type_str + "_ours.txt"
			}

			fmt.Printf("startBlockNum: %v, endBlockNum: %v\n", startBlockNum, endBlockNum)
			store.Start_range_state_query_from_path_store_leveldb(chaindata_path,
				proofdb_path, verionlist_db_path, prev_block_triedb_path,
				query_file_path, max_query_num, output_file_path,
				startBlockNum, endBlockNum)
			fmt.Printf("output file: %v\n", output_file_path)
		}
	}
}

func test_range_state_query_path_store2_diff_start() {
	// base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb"
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	chaindata_path := base_dir + "/geth/chaindata"

	dir_for_path_store := base_dir + "/geth/currrent_path_store"
	proofdb_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	// path store only before 160w
	// weekyl report: 1000000, 1050000
	var startBlockNum uint64
	var endBlockNum uint64

	var query_file_path string
	var output_file_path string

	var range_type_str string

	account_types := []int{1}                                                                            // 1: cold, 2: medium, 3: hot
	range_types := []int{1}                                                                              // 1: weekly, 5w block; 2: monthly, 216,000 block; 3: yearly, 2592000 block
	start_blks := []uint64{400000, 600000, 800000, 1000000, 1200000, 1400000, 1600000, 1800000, 2000000} // 800k, 1m, 1.2m, 1.5m, 1.7m, 2m
	for _, account_type := range account_types {
		for _, start_blk := range start_blks {
			for _, range_type := range range_types {

				query_file_cnt := 100
				max_query_num := 1000

				if range_type == 2 {
					startBlockNum = uint64(start_blk)
					endBlockNum = startBlockNum + uint64(50000)
					range_type_str = "monthly"
				} else if range_type == 3 {
					startBlockNum = uint64(500000)
					endBlockNum = uint64(2200000)
					range_type_str = "yearly"
				} else {
					startBlockNum = uint64(start_blk)
					endBlockNum = startBlockNum + uint64(50000)
					range_type_str = "weekly"
				}

				query_file_base_dir := "../test_hash/range_query_end_800000_cnt_" + fmt.Sprintf("%d", query_file_cnt) + "/"
				if account_type == 3 {
					query_file_path = query_file_base_dir + "hot_account.txt"
					output_file_path = query_file_base_dir + "hot_" + fmt.Sprint(startBlockNum) + range_type_str + "_ours.txt"
				} else if account_type == 2 {
					query_file_path = query_file_base_dir + "medium_account.txt"
					output_file_path = query_file_base_dir + "medium_" + fmt.Sprint(startBlockNum) + range_type_str + "_ours.txt"
				} else {
					query_file_path = query_file_base_dir + "cold_account.txt"
					output_file_path = query_file_base_dir + "cold_" + fmt.Sprint(startBlockNum) + range_type_str + "_ours.txt"
				}

				fmt.Printf("startBlockNum: %v, endBlockNum: %v\n", startBlockNum, endBlockNum)
				store.Start_range_state_query_from_path_store_leveldb(chaindata_path,
					proofdb_path, verionlist_db_path, prev_block_triedb_path,
					query_file_path, max_query_num, output_file_path,
					startBlockNum, endBlockNum)
				fmt.Printf("output file: %v\n", output_file_path)
			}
		}
	}
}

func test_range_state_query_path_store_wo_versionlist() {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	chaindata_path := base_dir + "/geth/chaindata"

	dir_for_path_store := base_dir + "/geth/currrent_path_store"
	proofdb_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	// path store only before 160w
	// weekyl report: 1000000, 1050000
	var startBlockNum uint64
	var endBlockNum uint64

	var query_file_path string
	var output_file_path string

	var range_type_str string

	account_types := []int{1, 2, 3} // 1: cold, 2: medium, 3: hot
	range_types := []int{1, 2}      // 1: weekly, 50400 block; 2: monthly, 201,600 block
	for _, range_type := range range_types {
		for _, account_type := range account_types {
			query_file_cnt := 100
			max_query_num := 1000

			if range_type == 2 {
				startBlockNum = uint64(1000000)
				endBlockNum = uint64(1216000)
				range_type_str = "monthly"
			} else {
				startBlockNum = uint64(1000000)
				endBlockNum = uint64(1050000)
				range_type_str = "weekly"
			}

			query_file_base_dir := "../test_hash/range_query_end_800000_cnt_" + fmt.Sprintf("%d", query_file_cnt) + "/"
			if account_type == 3 {
				query_file_path = query_file_base_dir + "hot_account.txt"
				output_file_path = query_file_base_dir + "hot_" + range_type_str + "_wo_versionlist.txt"
			} else if account_type == 2 {
				query_file_path = query_file_base_dir + "medium_account.txt"
				output_file_path = query_file_base_dir + "medium_" + range_type_str + "_wo_versionlist.txt"
			} else {
				query_file_path = query_file_base_dir + "cold_account.txt"
				output_file_path = query_file_base_dir + "cold_" + range_type_str + "_wo_versionlist.txt"
			}

			store.Start_range_state_query_from_path_store_wo_versionlist_leveldb(chaindata_path,
				proofdb_path, verionlist_db_path, prev_block_triedb_path,
				query_file_path, max_query_num, output_file_path,
				startBlockNum, endBlockNum)
			fmt.Printf("output file: %v\n", output_file_path)
		}
	}
}

func test_scan_tx_by_block_2m_pebbeldb_geth_naive() {
	ipc_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth.ipc"
	// query_file := "../test_hash/random_query_1990000_2000000.txt"
	output_file_path := "../test_hash/range_geth_naive_1999000_2000000.txt"

	// weekly report, [Jul-25-2016, Aug-02-2016]
	startBlockNum := uint64(1950000)
	endBlockNum := uint64(2000000)

	// AvgTxAmount
	// TxCnt
	scan_tx_by_block_geth(ipc_path, output_file_path, startBlockNum, endBlockNum)
	fmt.Printf("output file: %v\n", output_file_path)
}
func test_scan_tx_by_account_block_2m_pebbeldb_geth() {
	ipc_path := "/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth.ipc"
	// query_file := "../test_hash/random_query_1990000_2000000.txt"
	query_file := "../test_hash/query_naive.txt"
	output_file_path := "../test_hash/range_geth_naive_1999000_2000000.txt"

	// block range: 1912208 - 2002207 = 100000
	// startBlockNum := uint64(1912208 + 1)
	// endBlockNum := uint64(2002207 - 1)
	// weekly report, [Jul-25-2016, Aug-02-2016]
	startBlockNum := uint64(1950000)
	endBlockNum := uint64(2000000)

	// AvgOutAmount
	// OutDegree
	scan_tx_by_account_block_geth(ipc_path, query_file, output_file_path, startBlockNum, endBlockNum)
	fmt.Printf("output file: %v\n", output_file_path)
}

// 1. tx query
// 2. state query
func test_build_dataset_geth() {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	ipc_path := base_dir + "/geth.ipc"

	state_query_file := "../test_hash/range_query_end_800000_cnt_100/hot_account.txt"
	state_output_file := "../test_hash/build_dataset/state_weekly_geth.txt"
	startBlockNum := uint64(50000)
	endBlockNum := uint64(50000 + 50400)
	range_query_state_geth_naive(ipc_path, state_query_file, 1000, state_output_file, startBlockNum, endBlockNum)

	tx_query_file := state_query_file
	tx_output_file := "../test_hash/build_dataset/tx_weekly_geth.txt"
	startBlockNum = uint64(50000)
	endBlockNum = uint64(50000 + 50400)
	scan_tx_by_account_block_geth(ipc_path, tx_query_file, tx_output_file, startBlockNum, endBlockNum)
}

func test_build_dataset_ours() {
	base_dir := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup"
	chaindata_path := base_dir + "/geth/chaindata"

	// path store only before 160w
	dir_for_path_store := base_dir + "/geth/currrent_path_store"
	proofdb_path := dir_for_path_store + "/proof_path_store"
	prev_block_triedb_path := dir_for_path_store + "/prevBlockTriedb"
	verionlist_db_path := dir_for_path_store + "/versionlistDB"

	state_query_file := "../test_hash/range_query_end_800000_cnt_1000/hot_account.txt"
	state_output_file := "../test_hash/build_dataset/state_weekly_ours.txt"
	startBlockNum := uint64(50000)
	endBlockNum := uint64(50000 + 50400)
	store.Start_range_state_query_from_path_store_leveldb(chaindata_path,
		proofdb_path, verionlist_db_path, prev_block_triedb_path,
		state_query_file, 1000, state_output_file,
		startBlockNum, endBlockNum)
	fmt.Printf("output file: %v\n", state_output_file)

	tx_query_file := state_query_file
	tx_output_file := "../test_hash/build_dataset/tx_weekly_ours.txt"
	startBlockNum = uint64(50000)
	endBlockNum = uint64(50000 + 50400)
	columnStore.Build_dataset_scan_tx_by_account_block_column_store(tx_query_file, tx_output_file, startBlockNum, endBlockNum)
	fmt.Printf("output file: %v\n", tx_output_file)
}

func print_state_statistics(blockNumber uint64) {
	{
		// chaindata_path := "/home/cxa/eth-data/eth_hash3/geth/chaindata"
		// print_state_size(chaindata_path, 4615935, 4615936)
		// chaindata_path := "/media/cxa/4T_ETH/eth_hash_2m/geth/chaindata"
		// print_state_size(chaindata_path, 2000000, 2000001)

		// chaindata_path := "/home/cxa/eth-data/eth_hash3/geth/chaindata"
		// print_state_size(chaindata_path, 0, 706536)
	}

	{
		// chaindata_path := "/media/cxa/4T_ETH/ethereum/geth/chaindata"
		// print_leaf_leveldb(chaindata_path, 0, 8000000)
		// chaindata_path := "/media/cxa/4T_ETH/eth_hash_2m/geth/chaindata"
		// print_leaf_pebbledb(chaindata_path, 0, 3000000)
		// chaindata_path := "/media/cxa/4T_ETH/eth_hash_4m/geth/chaindata"
		// print_leaf_pebbledb(chaindata_path, 0, 5000000)
	}

	{
		chaindata_path := "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth/chaindata"
		reportIntvalSecond := time.Duration(3)
		startBlockNumber := uint64(100000)
		endBlockNumber := uint64(2400000)
		for i := startBlockNumber; i <= endBlockNumber; i += 100000 {
			fmt.Printf("block %d\n", i)
			start_analyzeTries(chaindata_path, i, reportIntvalSecond)
		}
	}

}

func test_generate_subtree_store() {
	// chaindata_path := "/home/cxa/eth-data/eth_hash3/geth/chaindata"
	// new_db_path := "/home/cxa/eth-data/eth_hash3/geth/chaindata_new"
	// startBlockNumber := uint64(0)
	// endBlockNumber := uint64(706536)
	// generate_subtree_range(startBlockNumber, endBlockNumber, chaindata_path, new_db_path)

	// generate_subtree(chaindata_path, new_db_path, 700000)

	// {
	// 	chaindata_path := "/media/cxa/4T_ETH/eth_hash_2m/geth/chaindata"
	// 	new_db_path := "/media/cxa/4T_ETH/eth_hash_2m/geth/chaindata_new"
	// 	generate_subtree_snapshot(chaindata_path, new_db_path, 2000000)
	// }

	chaindata_path := "/media/cxa/4T_ETH/eth_hash2m_pebbeldb/geth/chaindata"
	new_db_path := "/media/cxa/4T_ETH/eth_hash2m_pebbeldb/geth/chaindata_subtree_store_pebbeldb"
	// os delete new_db_path directory
	err := os.RemoveAll(new_db_path)
	if err != nil {
		fmt.Printf("Error deleting directory: %v\n", err)
	}

	startBlockNumber := uint64(1990000 - 1)
	endBlockNumber := uint64(2000000 + 1)
	store.Generate_subtree_range(startBlockNumber, endBlockNumber, chaindata_path, new_db_path)
}

func test_query_subtree() {
	new_db_path := "/home/cxa/eth-data/eth_hash3/geth/chaindata_new"
	query_file := "../test_hash/random_addr_blk.txt"
	output_file_path := "../test_hash/latency_subtree.txt"
	store.Start_query_proof_from_subtree_pebbeldb(new_db_path, query_file, output_file_path)
}
func test_query_2m_pebbeldb_subtree() {
	new_db_path := "/media/cxa/4T_ETH/eth_hash2m_pebbeldb/geth/chaindata_subtree_store_pebbeldb"
	query_file := "../test_hash/random_query_1990000_2000000.txt"
	output_file_path := "../test_hash/latency_subtree_1990000_2000000.txt"

	store.Start_query_proof_from_subtree_pebbeldb(new_db_path, query_file, output_file_path)
}
