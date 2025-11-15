package blockchain

import (
	"testing"
)

func TestKeyGeneration(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}

	if keyPair.PrivateKey == nil || keyPair.PublicKey == nil {
		t.Error("Generated key pair has nil keys")
	}
}

func TestSignAndVerifyData(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}

	data := []byte("test data to sign")
	
	signature, err := keyPair.SignData(data)
	if err != nil {
		t.Fatalf("Error signing data: %v", err)
	}

	err = keyPair.VerifySignature(data, signature)
	if err != nil {
		t.Errorf("Signature verification failed: %v", err)
	}

	// Test with wrong data
	wrongData := []byte("wrong data")
	err = keyPair.VerifySignature(wrongData, signature)
	if err == nil {
		t.Error("Signature verification should fail for wrong data")
	}
}

func TestTransactionSigning(t *testing.T) {
	// Generate a key pair
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}

	// Create a transaction
	tx := Transaction{
		From:      "Alice",
		To:        "Bob",
		Value:     10.0,
		Timestamp: 1234567890,
	}

	// Sign the transaction
	err = tx.SignTransaction(keyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Error signing transaction: %v", err)
	}

	// Verify the signature
	verified, err := tx.VerifyTransactionSignature()
	if err != nil || !verified {
		t.Errorf("Transaction signature verification failed: %v", err)
	}

	// Test with tampered transaction
	tx.Value = 100.0 // Tamper with the transaction
	verified, err = tx.VerifyTransactionSignature()
	if err == nil && verified {
		t.Error("Transaction signature should fail for tampered transaction")
	}
}

func TestBlockSigning(t *testing.T) {
	// Generate a key pair
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}

	// Create a block
	block := &Block{
		Header: BlockHeader{
			Index:     1,
			Timestamp: 1234567890,
			PrevHash:  "previous_hash",
			Hash:      "",
			Nonce:     123,
		},
		Data: BlockData{
			Transactions: []Transaction{
				{
					ID:        "tx1",
					From:      "Alice",
					To:        "Bob",
					Value:     10.0,
					Timestamp: 1234567890,
				},
			},
		},
	}

	// Sign the block
	err = block.SignBlock(keyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Error signing block: %v", err)
	}

	// Verify the block signature
	verified, err := block.VerifyBlockSignature()
	if err != nil || !verified {
		t.Errorf("Block signature verification failed: %v", err)
	}

	// Test with tampered block
	block.Header.Nonce = 456 // Tamper with the block
	verified, err = block.VerifyBlockSignature()
	if err == nil && verified {
		t.Error("Block signature should fail for tampered block")
	}
}

func TestAccountGeneration(t *testing.T) {
	keyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating key pair: %v", err)
	}

	address, err := GenerateAccountAddress(keyPair.PublicKey)
	if err != nil {
		t.Fatalf("Error generating account address: %v", err)
	}

	if len(address) == 0 {
		t.Error("Generated account address is empty")
	}

	// Generate another address from different key to ensure uniqueness
	anotherKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating second key pair: %v", err)
	}

	anotherAddress, err := GenerateAccountAddress(anotherKeyPair.PublicKey)
	if err != nil {
		t.Fatalf("Error generating second account address: %v", err)
	}

	if address == anotherAddress {
		t.Error("Account addresses from different keys should be different")
	}
}

func TestBlockchainWithSignatures(t *testing.T) {
	// Create a new blockchain
	bc := NewBlockchain()

	// Create a key pair for a sender
	senderKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating sender key pair: %v", err)
	}

	// Get sender's account address
	senderAddress, err := GetAccountAddressFromPublicKey(senderKeyPair.PublicKey)
	if err != nil {
		t.Fatalf("Error getting sender address: %v", err)
	}

	// Fund the sender address first
	bc.AddFundingTransaction(senderAddress, 100.0)

	// Add a signed transaction to the pool
	err = bc.AddTransactionToPool(senderAddress, "Bob", 50.0, senderKeyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Error adding transaction to pool: %v", err)
	}

	// Create key pair for miner
	minerKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating miner key pair: %v", err)
	}

	minerAddress, err := GetAccountAddressFromPublicKey(minerKeyPair.PublicKey)
	if err != nil {
		t.Fatalf("Error getting miner address: %v", err)
	}

	// Add a block with the transaction and miner signature
	err = bc.AddBlock(minerAddress, minerKeyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Error adding block: %v", err)
	}

	// Check that the blockchain is valid
	if !bc.IsChainValid() {
		t.Error("Blockchain should be valid after adding a signed block")
	}

	// Check that the new block has a signature
	newBlock := bc.Blocks[1] // Index 0 is genesis, 1 is the new block
	if newBlock.Header.Signature == "" {
		t.Error("New block should have a signature")
	}

	// Check that the transaction in the new block has a signature
	if len(newBlock.Data.Transactions) < 2 { // 1 reward + 1 from pool
		t.Errorf("Block should have at least 2 transactions, got %d", len(newBlock.Data.Transactions))
	}

	// The first transaction is the reward (no signature), the second should have a signature
	txWithSignature := newBlock.Data.Transactions[1] // Second transaction should have signature
	if txWithSignature.Signature == "" {
		t.Error("Transaction should have a signature")
	}
}