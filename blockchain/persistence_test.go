package blockchain

import (
	"crypto/rsa"
	"os"
	"testing"
)

func TestPersistence(t *testing.T) {
	// Create a temporary blockchain file name
	tempFile := "test_blockchain.json"

	// Clean up in case the file exists from a previous test run
	os.Remove(tempFile)

	// Create a new blockchain and add some blocks
	bc := NewBlockchain()

	// Fund the addresses before adding transactions
	var fundedAddresses []*rsa.PrivateKey

	// Add a few transactions to the pool
	for i := 0; i < 5; i++ {
		senderKeyPair, err := GenerateKeyPair()
		if err != nil {
			t.Fatalf("Error generating key pair: %v", err)
		}

		senderAddress, err := GetAccountAddressFromPublicKey(senderKeyPair.PublicKey)
		if err != nil {
			t.Fatalf("Error getting sender address: %v", err)
		}

		// Fund the sender address
		bc.AddFundingTransaction(senderAddress, 50.0)
		fundedAddresses = append(fundedAddresses, senderKeyPair.PrivateKey)

		recipientKeyPair, err := GenerateKeyPair()
		if err != nil {
			t.Fatalf("Error generating recipient key pair: %v", err)
		}

		recipientAddress, err := GetAccountAddressFromPublicKey(recipientKeyPair.PublicKey)
		if err != nil {
			t.Fatalf("Error getting recipient address: %v", err)
		}

		err = bc.AddTransactionToPool(senderAddress, recipientAddress, float64(i+1), senderKeyPair.PrivateKey)
		if err != nil {
			t.Fatalf("Error adding transaction: %v", err)
		}
	}

	// Add a block which should process some transactions
	minerKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating miner key pair: %v", err)
	}

	minerAddress, err := GetAccountAddressFromPublicKey(minerKeyPair.PublicKey)
	if err != nil {
		t.Fatalf("Error getting miner address: %v", err)
	}

	err = bc.AddBlock(minerAddress, minerKeyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Error adding block: %v", err)
	}

	// Verify we have the expected number of blocks and transactions in the pool
	initialBlockCount := len(bc.Blocks)
	initialPoolSize := len(bc.TransactionPool.Transactions)

	// Save the blockchain to file
	err = bc.SaveToFileWithPool(tempFile)
	if err != nil {
		t.Fatalf("Error saving blockchain: %v", err)
	}

	// Load the blockchain from file
	loadedBc, err := LoadFromFileWithPool(tempFile)
	if err != nil {
		t.Fatalf("Error loading blockchain: %v", err)
	}

	// Verify the loaded blockchain has the same properties
	if len(loadedBc.Blocks) != initialBlockCount {
		t.Errorf("Expected %d blocks, got %d", initialBlockCount, len(loadedBc.Blocks))
	}

	if len(loadedBc.TransactionPool.Transactions) != initialPoolSize {
		t.Errorf("Expected %d transactions in pool, got %d", initialPoolSize, len(loadedBc.TransactionPool.Transactions))
	}

	// Verify blockchain validity
	if !loadedBc.IsChainValid() {
		t.Error("Loaded blockchain is not valid")
	}

	// Add another block to the loaded blockchain to make sure it's fully functional
	newMinerKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Error generating new miner key pair: %v", err)
	}

	newMinerAddress, err := GetAccountAddressFromPublicKey(newMinerKeyPair.PublicKey)
	if err != nil {
		t.Fatalf("Error getting new miner address: %v", err)
	}

	err = loadedBc.AddBlock(newMinerAddress, newMinerKeyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Error adding block to loaded blockchain: %v", err)
	}

	// Verify the blockchain is still valid after adding a block
	if !loadedBc.IsChainValid() {
		t.Error("Loaded and modified blockchain is not valid")
	}

	// Clean up the test file
	os.Remove(tempFile)
}

func TestLoadNonExistentFile(t *testing.T) {
	// Test loading from a non-existent file - should create a new blockchain
	nonExistentFile := "nonexistent_blockchain.json"
	
	bc, err := LoadFromFileWithPool(nonExistentFile)
	if err != nil {
		t.Fatalf("Error loading from non-existent file: %v", err)
	}
	
	// Should have a genesis block
	if len(bc.Blocks) != 1 {
		t.Errorf("Expected 1 block (genesis), got %d", len(bc.Blocks))
	}
	
	// Should have an empty transaction pool
	if len(bc.TransactionPool.Transactions) != 0 {
		t.Errorf("Expected empty transaction pool, got %d transactions", len(bc.TransactionPool.Transactions))
	}
}

func TestInvalidBlockchainFile(t *testing.T) {
	// Create a temporary file with invalid content
	tempFile := "invalid_blockchain.json"
	err := os.WriteFile(tempFile, []byte("invalid json content"), 0644)
	if err != nil {
		t.Fatalf("Error creating invalid file: %v", err)
	}
	
	// Try to load from the invalid file - should return an error
	_, err = LoadFromFileWithPool(tempFile)
	if err == nil {
		t.Error("Expected error when loading invalid file, but got none")
	}
	
	// Clean up
	os.Remove(tempFile)
}