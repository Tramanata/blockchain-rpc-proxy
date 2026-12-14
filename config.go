package main

var CacheAllowList = []string{
	// Static / chain metadata
	"eth_chainId",
	"net_version",
	"web3_clientVersion",

	// Immutable by hash
	"eth_getBlockByHash",
	"eth_getBlockTransactionCountByHash",
	"eth_getTransactionByHash",
	"eth_getTransactionByBlockHashAndIndex",
	"eth_getTransactionReceipt",

	// Read-only state & block queries (safe with your 5s TTL)
	"eth_blockNumber",
	"eth_getBlockByNumber",
	"eth_getBlockTransactionCountByNumber",
	"eth_getTransactionByBlockNumberAndIndex",
	"eth_getBalance",
	"eth_getCode",
	"eth_getStorageAt",
	"eth_getTransactionCount",
	"eth_call",
	"eth_getLogs",
	"eth_gasPrice",
	"eth_maxPriorityFeePerGas",
	"eth_feeHistory",
}