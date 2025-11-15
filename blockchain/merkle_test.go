package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestMerkleRootCalculation(t *testing.T) {
	// Test with empty transactions
	emptyMerkleRoot := CalculateMerkleRoot([]Transaction{})
	if emptyMerkleRoot != "" {
		t.Errorf("Expected empty merkle root for empty transactions, got %s", emptyMerkleRoot)
	}

	// Test with single transaction
	tx1 := Transaction{
		ID:        "tx1",
		From:      "Alice",
		To:        "Bob",
		Value:     10.0,
		Timestamp: 1234567890,
	}
	
	singleMerkleRoot := CalculateMerkleRoot([]Transaction{tx1})
	// For single transaction, it should be double hash of the transaction ID
	hash1 := tx1.ID
	// First SHA256
	h1 := sha256.Sum256([]byte(hash1))
	// Second SHA256
	h2 := sha256.Sum256(h1[:])
	expectedSingle := hex.EncodeToString(h2[:])
	
	if singleMerkleRoot != expectedSingle {
		t.Errorf("Expected single transaction merkle root %s, got %s", expectedSingle, singleMerkleRoot)
	}

	// Test with two transactions
	tx2 := Transaction{
		ID:        "tx2",
		From:      "Bob",
		To:        "Charlie",
		Value:     5.0,
		Timestamp: 1234567891,
	}
	
	twoMerkleRoot := CalculateMerkleRoot([]Transaction{tx1, tx2})
	
	// Calculate expected manually: hash of (hash(tx1.ID) + hash(tx2.ID))
	tHash1 := tx1.ID
	tHash2 := tx2.ID
	h1_1 := sha256.Sum256([]byte(tHash1))
	h1_2 := sha256.Sum256(h1_1[:])
	h2_1 := sha256.Sum256([]byte(tHash2))
	h2_2 := sha256.Sum256(h2_1[:])
	
	combined := hex.EncodeToString(h1_2[:]) + hex.EncodeToString(h2_2[:])
	h3_1 := sha256.Sum256([]byte(combined))
	h3_2 := sha256.Sum256(h3_1[:])
	expectedTwo := hex.EncodeToString(h3_2[:])
	
	if twoMerkleRoot != expectedTwo {
		t.Errorf("Expected two transaction merkle root %s, got %s", expectedTwo, twoMerkleRoot)
	}

	// Test with four transactions to verify tree structure
	tx3 := Transaction{
		ID:        "tx3",
		From:      "Charlie",
		To:        "David",
		Value:     7.0,
		Timestamp: 1234567892,
	}
	
	tx4 := Transaction{
		ID:        "tx4",
		From:      "David",
		To:        "Eve",
		Value:     3.0,
		Timestamp: 1234567893,
	}
	
	fourMerkleRoot := CalculateMerkleRoot([]Transaction{tx1, tx2, tx3, tx4})
	
	// Manual calculation of 4-transaction Merkle root:
	// Level 0: hash1=hash(tx1), hash2=hash(tx2), hash3=hash(tx3), hash4=hash(tx4)
	tHash1_new := tx1.ID
	tHash2_new := tx2.ID
	tHash3_new := tx3.ID
	tHash4_new := tx4.ID
	h1_1_new := sha256.Sum256([]byte(tHash1_new))
	h1_2_new := sha256.Sum256(h1_1_new[:])
	h2_1_new := sha256.Sum256([]byte(tHash2_new))
	h2_2_new := sha256.Sum256(h2_1_new[:])
	h3_1_new := sha256.Sum256([]byte(tHash3_new))
	h3_2_new := sha256.Sum256(h3_1_new[:])
	h4_1_new := sha256.Sum256([]byte(tHash4_new))
	h4_2_new := sha256.Sum256(h4_1_new[:])

	hash1_new := hex.EncodeToString(h1_2_new[:])
	hash2_new := hex.EncodeToString(h2_2_new[:])
	hash3_new := hex.EncodeToString(h3_2_new[:])
	hash4_new := hex.EncodeToString(h4_2_new[:])

	// Level 1: hashL=hash(hash1+hash2), hashR=hash(hash3+hash4)
	level1Left_new := hash1_new + hash2_new
	level1Right_new := hash3_new + hash4_new
	l1l_new := sha256.Sum256([]byte(level1Left_new))
	l1l2_new := sha256.Sum256(l1l_new[:])
	l1r_new := sha256.Sum256([]byte(level1Right_new))
	l1r2_new := sha256.Sum256(l1r_new[:])

	hashL_new := hex.EncodeToString(l1l2_new[:])
	hashR_new := hex.EncodeToString(l1r2_new[:])

	// Level 2: root=hash(hashL+hashR)
	finalCombined_new := hashL_new + hashR_new
	finalHash1_new := sha256.Sum256([]byte(finalCombined_new))
	finalHash2_new := sha256.Sum256(finalHash1_new[:])
	expectedFour_new := hex.EncodeToString(finalHash2_new[:])

	if fourMerkleRoot != expectedFour_new {
		t.Errorf("Expected four transaction merkle root %s, got %s", expectedFour_new, fourMerkleRoot)
	}
}

func TestMerkleRootInBlock(t *testing.T) {
	// Create a blockchain
	bc := NewBlockchain()
	
	// Create some transactions
	keyPair1, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}
	
	address1, err := GetAccountAddressFromPublicKey(keyPair1.PublicKey)
	if err != nil {
		t.Fatalf("Error getting address: %v", err)
	}
	
	keyPair2, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}
	
	address2, err := GetAccountAddressFromPublicKey(keyPair2.PublicKey)
	if err != nil {
		t.Fatalf("Error getting address: %v", err)
	}
	
	// Fund the sender
	bc.AddFundingTransaction(address1, 50.0)
	
	// Add a transaction to the pool
	err = bc.AddTransactionToPool(address1, address2, 10.0, keyPair1.PrivateKey)
	if err != nil {
		t.Fatalf("Error adding transaction to pool: %v", err)
	}
	
	// Create miner key pair
	minerKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating miner key pair: %v", err)
	}
	
	minerAddress, err := GetAccountAddressFromPublicKey(minerKeyPair.PublicKey)
	if err != nil {
		t.Fatalf("Error getting miner address: %v", err)
	}
	
	// Add a block - this should calculate and set the Merkle root
	err = bc.AddBlock(minerAddress, minerKeyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Error adding block: %v", err)
	}
	
	// Get the latest block
	newBlock := bc.GetLatestBlock()
	if newBlock == nil {
		t.Fatalf("Expected a new block, got nil")
	}
	
	// Check that the Merkle root is set
	if newBlock.Header.MerkleRoot == "" {
		t.Error("Expected Merkle root to be set in the block header")
	}
	
	// Check that the Merkle root matches the calculated root for the transactions in the block
	calculatedRoot := CalculateMerkleRoot(newBlock.Data.Transactions)
	if newBlock.Header.MerkleRoot != calculatedRoot {
		t.Errorf("Block Merkle root %s doesn't match calculated root %s", newBlock.Header.MerkleRoot, calculatedRoot)
	}
}

func TestMerkleRootWithGenesisBlock(t *testing.T) {
	// Create a new blockchain
	bc := NewBlockchain()
	
	// Get the genesis block
	genesisBlock := bc.Blocks[0]
	
	// Check that the genesis block has a Merkle root
	if genesisBlock.Header.MerkleRoot == "" {
		t.Error("Genesis block should have a Merkle root")
	}
	
	// Check that the Merkle root matches the calculated root for the genesis transaction
	calculatedRoot := CalculateMerkleRoot(genesisBlock.Data.Transactions)
	if genesisBlock.Header.MerkleRoot != calculatedRoot {
		t.Errorf("Genesis block Merkle root %s doesn't match calculated root %s", genesisBlock.Header.MerkleRoot, calculatedRoot)
	}
}

func TestMerkleTreeVerification(t *testing.T) {
	// Create some transactions
	txs := []Transaction{
		{ID: "tx1", From: "A", To: "B", Value: 10, Timestamp: 1},
		{ID: "tx2", From: "B", To: "C", Value: 20, Timestamp: 2},
		{ID: "tx3", From: "C", To: "D", Value: 30, Timestamp: 3},
		{ID: "tx4", From: "D", To: "E", Value: 40, Timestamp: 4},
	}
	
	txIds := make([]string, len(txs))
	for i, tx := range txs {
		txIds[i] = tx.ID
	}
	
	// Calculate expected Merkle root
	expectedRoot := CalculateMerkleRoot(txs)
	
	// Verify the Merkle tree
	if !VerifyMerkleTree(txIds, expectedRoot) {
		t.Error("Merkle tree verification should pass with correct root")
	}
	
	// Verify with incorrect root should fail
	if VerifyMerkleTree(txIds, "incorrect_root") {
		t.Error("Merkle tree verification should fail with incorrect root")
	}
	
	// Verify with empty transactions
	if !VerifyMerkleTree([]string{}, "") {
		t.Error("Empty Merkle tree verification should pass with empty root")
	}
	
	// Verify empty transactions with non-empty root should fail
	if VerifyMerkleTree([]string{}, "some_root") {
		t.Error("Empty Merkle tree verification should fail with non-empty root")
	}
}

func TestBlockHashIncludesMerkleRoot(t *testing.T) {
	// Create a blockchain
	bc := NewBlockchain()
	
	// Create some transactions
	keyPair1, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}
	
	address1, err := GetAccountAddressFromPublicKey(keyPair1.PublicKey)
	if err != nil {
		t.Fatalf("Error getting address: %v", err)
	}
	
	keyPair2, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}
	
	address2, err := GetAccountAddressFromPublicKey(keyPair2.PublicKey)
	if err != nil {
		t.Fatalf("Error getting address: %v", err)
	}
	
	// Fund the sender
	bc.AddFundingTransaction(address1, 50.0)
	
	// Add a transaction to the pool
	err = bc.AddTransactionToPool(address1, address2, 10.0, keyPair1.PrivateKey)
	if err != nil {
		t.Fatalf("Error adding transaction to pool: %v", err)
	}
	
	// Create miner key pair
	minerKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating miner key pair: %v", err)
	}
	
	minerAddress, err := GetAccountAddressFromPublicKey(minerKeyPair.PublicKey)
	if err != nil {
		t.Fatalf("Error getting miner address: %v", err)
	}
	
	// Add a block
	err = bc.AddBlock(minerAddress, minerKeyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Error adding block: %v", err)
	}
	
	// Get the new block
	newBlock := bc.GetLatestBlock()
	
	// Calculate hash manually to verify it includes MerkleRoot
	manuallyCalculatedHash := newBlock.CalculateHash()
	
	// The block's stored hash should match the manually calculated hash
	if newBlock.Header.Hash != manuallyCalculatedHash {
		t.Errorf("Block hash %s doesn't match manually calculated hash %s", newBlock.Header.Hash, manuallyCalculatedHash)
	}
}