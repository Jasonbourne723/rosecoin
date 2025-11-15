package blockchain

import (
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// UTXO represents an unspent transaction output
type UTXO struct {
	TxID    string  // Transaction ID
	Index   int     // Index of the output in the transaction
	Address string  // Address that owns this output
	Value   float64 // Amount of coins
}

// UTXOSet represents the set of all unspent transaction outputs
type UTXOSet struct {
	UTXOs map[string]UTXO // Key is TxID:Index format
}

// Initialize a new UTXO set
func NewUTXOSet() *UTXOSet {
	return &UTXOSet{
		UTXOs: make(map[string]UTXO),
	}
}

// FindUTXOs finds all UTXOs for a given address
func (utxoSet *UTXOSet) FindUTXOs(address string) []UTXO {
	var utxos []UTXO
	for _, utxo := range utxoSet.UTXOs {
		if utxo.Address == address {
			utxos = append(utxos, utxo)
		}
	}
	return utxos
}

// FindUTXOsByAddresses finds all UTXOs for given addresses
func (utxoSet *UTXOSet) FindUTXOsByAddresses(addresses []string) []UTXO {
	var utxos []UTXO
	for _, utxo := range utxoSet.UTXOs {
		for _, addr := range addresses {
			if utxo.Address == addr {
				utxos = append(utxos, utxo)
				break
			}
		}
	}
	return utxos
}

// GetBalance calculates the total balance for an address
func (utxoSet *UTXOSet) GetBalance(address string) float64 {
	utxos := utxoSet.FindUTXOs(address)
	var balance float64
	for _, utxo := range utxos {
		balance += utxo.Value
	}
	return balance
}

// GetBalanceMultiple calculates the total balance for multiple addresses
func (utxoSet *UTXOSet) GetBalanceMultiple(addresses []string) float64 {
	var balance float64
	for _, addr := range addresses {
		balance += utxoSet.GetBalance(addr)
	}
	return balance
}

// Contains checks if a specific UTXO exists
func (utxoSet *UTXOSet) Contains(txID string, index int) bool {
	key := fmt.Sprintf("%s:%d", txID, index)
	_, exists := utxoSet.UTXOs[key]
	return exists
}

// AddUTXO adds a new UTXO to the set
func (utxoSet *UTXOSet) AddUTXO(txID string, index int, address string, value float64) {
	key := fmt.Sprintf("%s:%d", txID, index)
	utxoSet.UTXOs[key] = UTXO{
		TxID:    txID,
		Index:   index,
		Address: address,
		Value:   value,
	}
}

// RemoveUTXO removes a UTXO from the set
func (utxoSet *UTXOSet) RemoveUTXO(txID string, index int) {
	key := fmt.Sprintf("%s:%d", txID, index)
	delete(utxoSet.UTXOs, key)
}

// UpdateUTXOSet updates the UTXO set based on the transactions in a block
func (bc *Blockchain) UpdateUTXOSet(block *Block) {
	for _, tx := range block.Data.Transactions {
		// Process each transaction in the block
		_ = bc.ProcessTransaction(tx) // Error is not checked here as block is assumed to be valid
	}
}

// ProcessTransaction updates the UTXO set based on a transaction
func (bc *Blockchain) ProcessTransaction(tx Transaction) error {
	// For system transactions (like mining rewards), add new UTXOs
	if tx.From == "System" {
		// Add new UTXO for the recipient
		key := fmt.Sprintf("%s:%d", tx.ID, 0) // Index 0 for the single output
		bc.UTXOSet.UTXOs[key] = UTXO{
			TxID:    tx.ID,
			Index:   0,
			Address: tx.To,
			Value:   tx.Value,
		}
		return nil
	}

	// For regular transactions, find available UTXOs from sender
	availableUTXOs := bc.UTXOSet.FindUTXOs(tx.From)

	// Sum up available balance
	var availableBalance float64
	for _, utxo := range availableUTXOs {
		availableBalance += utxo.Value
	}

	// Check if sender has sufficient balance
	if availableBalance < tx.Value {
		return fmt.Errorf("insufficient balance: sender has %.2f, wants to send %.2f", availableBalance, tx.Value)
	}

	// Find UTXOs to spend (simple greedy approach)
	var spentValue float64
	var spentUTXOs []UTXO
	for _, utxo := range availableUTXOs {
		spentUTXOs = append(spentUTXOs, utxo)
		spentValue += utxo.Value
		if spentValue >= tx.Value {
			break
		}
	}

	// Remove spent UTXOs
	for _, utxo := range spentUTXOs {
		delete(bc.UTXOSet.UTXOs, fmt.Sprintf("%s:%d", utxo.TxID, utxo.Index))
	}

	// Add new UTXO for the recipient
	receiverUTXOKey := fmt.Sprintf("%s:%d", tx.ID, 0)
	bc.UTXOSet.UTXOs[receiverUTXOKey] = UTXO{
		TxID:    tx.ID,
		Index:   0, // Index 0 for the receiver output
		Address: tx.To,
		Value:   tx.Value,
	}

	// If there's change, create a UTXO for the sender
	change := spentValue - tx.Value
	if change > 0 {
		changeUTXOKey := fmt.Sprintf("%s:%d", tx.ID, 1) // Index 1 for change output
		bc.UTXOSet.UTXOs[changeUTXOKey] = UTXO{
			TxID:    tx.ID,
			Index:   1,
			Address: tx.From, // Change goes back to sender
			Value:   change,
		}
	}

	return nil
}

// TransactionPool stores pending transactions
type TransactionPool struct {
	Transactions []Transaction
}

// AddTransaction adds a transaction to the pool
func (tp *TransactionPool) AddTransaction(tx Transaction) {
	tp.Transactions = append(tp.Transactions, tx)
}

// GetAndRemoveTransactions gets and removes up to maxCount transactions from the pool
func (tp *TransactionPool) GetAndRemoveTransactions(maxCount int) []Transaction {
	var txs []Transaction

	if len(tp.Transactions) <= maxCount {
		// If we have fewer than maxCount transactions, return all and clear the pool
		txs = tp.Transactions
		tp.Transactions = []Transaction{} // Clear the pool
	} else {
		// Take only the first maxCount transactions
		txs = tp.Transactions[:maxCount]
		// Update the pool to contain remaining transactions
		tp.Transactions = tp.Transactions[maxCount:]
	}

	return txs
}

// GetAllTransactions gets a copy of all transactions without clearing the pool
func (tp *TransactionPool) GetAllTransactions() []Transaction {
	txs := make([]Transaction, len(tp.Transactions))
	copy(txs, tp.Transactions)
	return txs
}

// GetTransactionCount returns the number of pending transactions
func (tp *TransactionPool) GetTransactionCount() int {
	return len(tp.Transactions)
}

// Blockchain represents the chain of blocks
type Blockchain struct {
	Blocks          []*Block
	TransactionPool TransactionPool
	UTXOSet         *UTXOSet
}

// NewBlockchain creates a new blockchain with genesis block
func NewBlockchain() *Blockchain {
	bc := &Blockchain{
		Blocks:          []*Block{GenesisBlock()},
		TransactionPool: TransactionPool{Transactions: []Transaction{}},
		UTXOSet:         NewUTXOSet(),
	}

	// Initialize UTXO set with the genesis transaction
	genesisBlock := bc.Blocks[0]
	for i, tx := range genesisBlock.Data.Transactions {
		utxoKey := fmt.Sprintf("%s:%d", tx.ID, i)
		bc.UTXOSet.UTXOs[utxoKey] = UTXO{
			TxID:    tx.ID,
			Index:   i,
			Address: tx.To, // In the genesis case, the "To" field gets the coins
			Value:   tx.Value,
		}
	}

	return bc
}

// GenesisBlock creates the first block in the blockchain
func GenesisBlock() *Block {
	// Create a genesis transaction
	genesisTx := Transaction{
		ID:        "", // Will be set by SetID()
		From:      "System",
		To:        "Genesis",
		Value:     0.0,
		Timestamp: time.Now().Unix(),
		Signature: "", // System transactions don't have signatures
		PublicKey: "", // System transactions don't have public keys
	}
	genesisTx.SetID() // Set the transaction ID

	// Calculate the Merkle root for the genesis block
	merkleRoot := CalculateMerkleRoot([]Transaction{genesisTx})

	genesisBlock := &Block{
		Header: BlockHeader{
			Index:      0,
			Timestamp:  time.Now().Unix(),
			PrevHash:   "0",
			MerkleRoot: merkleRoot,
			Nonce:      0,
			Signature:  "", // Genesis block doesn't have a signature
			PublicKey:  "", // Genesis block doesn't have a public key
		},
		Data: BlockData{
			Transactions: []Transaction{genesisTx},
		},
	}
	genesisBlock.Header.Hash = genesisBlock.CalculateHash()
	return genesisBlock
}

// GetLatestBlock returns the most recent block in the blockchain
func (bc *Blockchain) GetLatestBlock() *Block {
	if len(bc.Blocks) == 0 {
		return nil
	}
	return bc.Blocks[len(bc.Blocks)-1]
}

// AddTransactionToPool adds a transaction to the pool
func (bc *Blockchain) AddTransactionToPool(from, to string, value float64, senderPrivateKey *rsa.PrivateKey) error {
	tx := Transaction{
		From:      from,
		To:        to,
		Value:     value,
		Timestamp: time.Now().Unix(),
		Signature: "", // Will be set by SignTransaction
		PublicKey: "", // Will be set by SignTransaction
	}

	// Sign the transaction if a private key is provided
	if senderPrivateKey != nil {
		err := tx.SignTransaction(senderPrivateKey)
		if err != nil {
			return err
		}
	} else {
		// For system transactions (like block rewards), set empty signature
		tx.Signature = ""
		tx.PublicKey = ""
	}

	tx.SetID()

	// Validate the transaction before adding it to the pool
	if !bc.ValidateTransaction(tx) {
		return fmt.Errorf("transaction validation failed: insufficient balance or invalid transaction")
	}

	bc.TransactionPool.AddTransaction(tx)
	return nil
}

// AddBlock adds a new block to the blockchain with up to 5 transactions from the pool
func (bc *Blockchain) AddBlock(minerAddress string, minerPrivateKey *rsa.PrivateKey) error {
	latestBlock := bc.GetLatestBlock()
	if latestBlock == nil {
		return fmt.Errorf("latest block is nil")
	}

	// Get up to 5 transactions from the pool and remove them
	transactionsToInclude := bc.TransactionPool.GetAndRemoveTransactions(5)

	// Create block reward transaction for the miner
	rewardTx := Transaction{
		ID:        "",           // Will be set by SetID()
		From:      "System",     // Indicates this is a reward from the system
		To:        minerAddress, // The miner receives the reward
		Value:     50.0,         // Block reward of 50 coins
		Timestamp: time.Now().Unix(),
		Signature: "", // System transactions don't have signatures
		PublicKey: "", // System transactions don't have public keys
	}
	rewardTx.SetID()

	// Add the reward transaction as the first transaction in the block
	transactionsToInclude = append([]Transaction{rewardTx}, transactionsToInclude...)

	// Calculate the Merkle root for the block's transactions
	merkleRoot := CalculateMerkleRoot(transactionsToInclude)

	// If there are no other transactions, just the reward, we still create the block
	// (no need for the default transaction in this case since we have the reward)

	newBlock := &Block{
		Header: BlockHeader{
			Index:      latestBlock.Header.Index + 1,
			Timestamp:  time.Now().Unix(),
			PrevHash:   latestBlock.Header.Hash,
			MerkleRoot: merkleRoot,
			Nonce:      0,
			Signature:  "", // Will be set by SignBlock
			PublicKey:  "", // Will be set by SignBlock
		},
		Data: BlockData{
			Transactions: transactionsToInclude,
		},
	}

	// Mine the block with difficulty 2
	difficulty := 2
	newBlock.MineBlock(difficulty)

	// Sign the block with the miner's private key
	if minerPrivateKey != nil {
		err := newBlock.SignBlock(minerPrivateKey)
		if err != nil {
			return err
		}
	}

	bc.Blocks = append(bc.Blocks, newBlock)

	// Update the UTXO set based on the transactions in the new block
	bc.UpdateUTXOSet(newBlock)

	return nil
}

// IsChainValid checks if the blockchain is valid
func (bc *Blockchain) IsChainValid() bool {
	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		previousBlock := bc.Blocks[i-1]

		// Check if the current block's hash is valid
		if currentBlock.Header.Hash != currentBlock.CalculateHash() {
			return false
		}

		// Check if the current block's previous hash matches the previous block's hash
		if currentBlock.Header.PrevHash != previousBlock.Header.Hash {
			return false
		}

		// Validate transactions in the current block
		if !bc.IsBlockValid(currentBlock) {
			return false
		}

		// Verify the block signature
		verified, err := currentBlock.VerifyBlockSignature()
		if err != nil || !verified {
			return false
		}
	}
	return true
}

// ValidateTransaction checks if a transaction is valid
// For block rewards, it verifies that rewards are only given to the proper miner
func (bc *Blockchain) ValidateTransaction(tx Transaction) bool {
	// Block reward transactions are valid if they come from "System"
	if tx.From == "System" {
		// Valid block reward transactions have fixed reward amount
		return tx.Value == 50.0
	}

	// For regular transactions, verify the signature
	verified, err := tx.VerifyTransactionSignature()
	if err != nil || !verified {
		return false
	}

	// Check if the sender has sufficient balance using UTXOs
	senderBalance := bc.UTXOSet.GetBalance(tx.From)
	if senderBalance < tx.Value {
		// Sender doesn't have enough funds
		return false
	}

	return true
}

// IsBlockValid validates transactions in a block
func (bc *Blockchain) IsBlockValid(block *Block) bool {
	for _, tx := range block.Data.Transactions {
		if !bc.ValidateTransaction(tx) {
			return false
		}
	}
	return true
}

// GetAccountAddressFromPublicKey generates an account address from a public key
func GetAccountAddressFromPublicKey(publicKey *rsa.PublicKey) (string, error) {
	return GenerateAccountAddress(publicKey)
}

// AddBatchTransactions creates and adds 100 transactions to the pool automatically
func (bc *Blockchain) AddBatchTransactions() error {
	// First create a few addresses with initial funds
	var fundedAddresses []string
	for i := 0; i < 10; i++ {
		keyPair, err := GenerateKeyPair()
		if err != nil {
			return fmt.Errorf("error generating key pair for funding address %d: %v", i, err)
		}

		address, err := GetAccountAddressFromPublicKey(keyPair.PublicKey)
		if err != nil {
			return fmt.Errorf("error getting address for funding address %d: %v", i, err)
		}

		// Fund the address with coins
		bc.AddFundingTransaction(address, 1000.0) // Give 1000 coins to each address
		fundedAddresses = append(fundedAddresses, address)
	}

	// Now create 100 transactions using these funded addresses
	for i := 0; i < 100; i++ {
		// Select a sender from funded addresses (or create a new one and fund it)
		var senderAddress string
		var senderPrivateKey *rsa.PrivateKey

		// For every 10 transactions, fund a new address; otherwise, reuse existing funded addresses
		if i%10 == 0 && i > 0 {
			// Fund a new address
			keyPair, err := GenerateKeyPair()
			if err != nil {
				return fmt.Errorf("error generating key pair for transaction %d: %v", i, err)
			}

			senderAddress, err = GetAccountAddressFromPublicKey(keyPair.PublicKey)
			if err != nil {
				return fmt.Errorf("error generating sender address for transaction %d: %v", i, err)
			}

			// Fund the new address
			bc.AddFundingTransaction(senderAddress, 50.0)
			senderPrivateKey = keyPair.PrivateKey
		} else {
			// Use an already funded address
			// In a real implementation, we'd need to track private keys too
			// For simplicity we'll generate a new address and fund it just for this transaction
			keyPair, err := GenerateKeyPair()
			if err != nil {
				return fmt.Errorf("error generating key pair for transaction %d: %v", i, err)
			}

			senderAddress, err = GetAccountAddressFromPublicKey(keyPair.PublicKey)
			if err != nil {
				return fmt.Errorf("error generating sender address for transaction %d: %v", i, err)
			}

			// Fund the new address
			bc.AddFundingTransaction(senderAddress, 20.0)
			senderPrivateKey = keyPair.PrivateKey
		}

		// Generate recipient key pair
		recipientKeyPair, err := GenerateKeyPair()
		if err != nil {
			return fmt.Errorf("error generating recipient key pair for transaction %d: %v", i, err)
		}

		recipientAddress, err := GetAccountAddressFromPublicKey(recipientKeyPair.PublicKey)
		if err != nil {
			return fmt.Errorf("error generating recipient address for transaction %d: %v", i, err)
		}

		// Create and add transaction with value between 1 and 10
		transactionValue := float64((i % 10) + 1)
		err = bc.AddTransactionToPool(senderAddress, recipientAddress, transactionValue, senderPrivateKey)
		if err != nil {
			return fmt.Errorf("error adding transaction %d to pool: %v", i, err)
		}
	}

	return nil
}

// ReplaceChain replaces the current chain with a new one if it's valid and longer
func (bc *Blockchain) ReplaceChain(newBlocks []*Block) {
	if len(newBlocks) <= len(bc.Blocks) {
		return // New chain is not longer, so don't replace
	}

	// Validate the new chain
	newChain := &Blockchain{
		Blocks:          newBlocks,
		TransactionPool: bc.TransactionPool, // Use the same transaction pool as the current blockchain
		UTXOSet:         NewUTXOSet(),       // Create a new UTXO set for the new chain
	}
	if newChain.IsChainValid() {
		// New chain is valid and longer, so replace
		bc.Blocks = newBlocks
		// Recreate UTXO set for the new chain
		bc.UTXOSet = NewUTXOSet()
		for _, block := range bc.Blocks {
			bc.UpdateUTXOSet(block)
		}
	}
}

// SaveToFile saves the blockchain to a JSON file
func (bc *Blockchain) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(bc.Blocks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadFromFile loads the blockchain from a JSON file
func LoadFromFile(filename string) (*Blockchain, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var blocks []*Block
	if err := json.Unmarshal(data, &blocks); err != nil {
		return nil, err
	}

	// Check if the loaded blockchain is valid
	tempChain := &Blockchain{Blocks: blocks}
	if !tempChain.IsChainValid() {
		return nil, fmt.Errorf("loaded blockchain is invalid")
	}

	return &Blockchain{
		Blocks:          blocks,
		TransactionPool: TransactionPool{Transactions: []Transaction{}}, // Start with empty transaction pool
	}, nil
}

// SaveToFileWithPool saves the blockchain, transaction pool and UTXOs to a JSON file
func (bc *Blockchain) SaveToFileWithPool(filename string) error {
	blockchainData := struct {
		Blocks          []*Block        `json:"blocks"`
		TransactionPool TransactionPool `json:"transactionPool"`
		UTXOs           map[string]UTXO `json:"utxos"`
	}{
		Blocks:          bc.Blocks,
		TransactionPool: bc.TransactionPool,
		UTXOs:           bc.UTXOSet.UTXOs,
	}

	data, err := json.MarshalIndent(blockchainData, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadFromFileWithPool loads the blockchain, transaction pool and UTXOs from a JSON file
func LoadFromFileWithPool(filename string) (*Blockchain, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			// If file doesn't exist, create a new blockchain with genesis block
			return NewBlockchain(), nil
		}
		return nil, err
	}

	var blockchainData struct {
		Blocks          []*Block        `json:"blocks"`
		TransactionPool TransactionPool `json:"transactionPool"`
		UTXOs           map[string]UTXO `json:"utxos"`
	}

	if err := json.Unmarshal(data, &blockchainData); err != nil {
		return nil, err
	}

	// Validate only the blockchain structure without checking transaction validity
	// since we might not have the UTXO set built yet
	for i := 1; i < len(blockchainData.Blocks); i++ {
		currentBlock := blockchainData.Blocks[i]
		previousBlock := blockchainData.Blocks[i-1]

		// Check if the current block's hash is valid
		blockHash := currentBlock.CalculateHash()
		if currentBlock.Header.Hash != blockHash {
			return nil, fmt.Errorf("loaded blockchain is invalid: block %d has wrong hash", i)
		}

		// Check if the current block's previous hash matches the previous block's hash
		if currentBlock.Header.PrevHash != previousBlock.Header.Hash {
			return nil, fmt.Errorf("loaded blockchain is invalid: block %d has wrong previous hash", i)
		}

		// Verify the block signature (skip for genesis block at index 0)
		verified, err := currentBlock.VerifyBlockSignature()
		if err != nil || !verified {
			return nil, fmt.Errorf("loaded blockchain is invalid: block %d has invalid signature", i)
		}
	}

	// Create UTXO set - if UTXOs were saved, use them, otherwise rebuild from blocks
	utxoSet := NewUTXOSet()
	if blockchainData.UTXOs != nil {
		// Use the saved UTXO set
		utxoSet.UTXOs = blockchainData.UTXOs
	} else {
		// Rebuild UTXO set from blocks (for backward compatibility or if UTXOs weren't saved)
		utxoSet = NewUTXOSet() // Start with empty set
		// Process all transactions in all blocks to recreate UTXOs
		for _, block := range blockchainData.Blocks {
			for _, tx := range block.Data.Transactions {
				// Add UTXO for this transaction output
				utxoKey := fmt.Sprintf("%s:%d", tx.ID, 0) // Simplified - in reality might have multiple outputs
				utxoSet.UTXOs[utxoKey] = UTXO{
					TxID:    tx.ID,
					Index:   0,
					Address: tx.To,
					Value:   tx.Value,
				}
			}
		}
	}

	return &Blockchain{
		Blocks:          blockchainData.Blocks,
		TransactionPool: blockchainData.TransactionPool,
		UTXOSet:         utxoSet,
	}, nil
}

// AddFundingTransaction adds a funding transaction for testing purposes
// This simulates a mining reward to fund an address
func (bc *Blockchain) AddFundingTransaction(address string, amount float64) {
	fundingTx := Transaction{
		ID:        "",
		From:      "System",
		To:        address,
		Value:     amount,
		Timestamp: time.Now().Unix(),
		Signature: "",
		PublicKey: "",
	}
	fundingTx.SetID()

	// Add to UTXO set directly since this is a system transaction
	utxoKey := fmt.Sprintf("%s:%d", fundingTx.ID, 0)
	bc.UTXOSet.UTXOs[utxoKey] = UTXO{
		TxID:    fundingTx.ID,
		Index:   0,
		Address: fundingTx.To,
		Value:   fundingTx.Value,
	}
}

// Helper function to double hash data using SHA256
func doubleHash(data string) string {
	// First hash
	hash1 := sha256.Sum256([]byte(data))
	// Second hash
	hash2 := sha256.Sum256(hash1[:])
	return hex.EncodeToString(hash2[:])
}

// CalculateMerkleRoot calculates the Merkle root for a list of transactions
func CalculateMerkleRoot(transactions []Transaction) string {
	if len(transactions) == 0 {
		return ""
	}

	if len(transactions) == 1 {
		// For a single transaction, return double hash of its ID
		return doubleHash(transactions[0].ID)
	}

	// Create a list of transaction hashes
	hashes := make([]string, len(transactions))
	for i, tx := range transactions {
		hashes[i] = doubleHash(tx.ID)
	}

	// Build the Merkle tree level by level until we have a single root
	for len(hashes) > 1 {
		var newLevel []string

		// Process pairs of hashes
		for i := 0; i < len(hashes); i += 2 {
			left := hashes[i]

			var right string
			if i+1 < len(hashes) {
				// If there's a right sibling, use it
				right = hashes[i+1]
			} else {
				// If there's no right sibling, duplicate the left one (Bitcoin behavior)
				right = left
			}

			// Concatenate and hash the pair
			combined := left + right
			newHash := doubleHash(combined)
			newLevel = append(newLevel, newHash)
		}

		hashes = newLevel
	}

	return hashes[0]
}

// VerifyMerkleTree verifies the structure of a Merkle tree given a list of transaction IDs and the root
func VerifyMerkleTree(txIds []string, expectedRoot string) bool {
	if len(txIds) == 0 {
		return expectedRoot == ""
	}

	// Recalculate the Merkle root from the transaction IDs
	hashes := make([]string, len(txIds))
	for i, id := range txIds {
		hashes[i] = doubleHash(id)
	}

	for len(hashes) > 1 {
		var newLevel []string

		for i := 0; i < len(hashes); i += 2 {
			left := hashes[i]

			var right string
			if i+1 < len(hashes) {
				right = hashes[i+1]
			} else {
				right = left // Duplicate if odd number of nodes
			}

			combined := left + right
			newHash := doubleHash(combined)
			newLevel = append(newLevel, newHash)
		}

		hashes = newLevel
	}

	return hashes[0] == expectedRoot
}
