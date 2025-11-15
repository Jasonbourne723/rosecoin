package blockchain

import (
	"crypto/rsa"
	"testing"
)

func TestBatchTransactions(t *testing.T) {
	// Create a new blockchain
	bc := NewBlockchain()
	
	// Verify initial state
	if len(bc.TransactionPool.Transactions) != 0 {
		t.Errorf("Expected 0 transactions in pool initially, got %d", len(bc.TransactionPool.Transactions))
	}
	
	// Add 100 transactions
	err := bc.AddBatchTransactions()
	if err != nil {
		t.Fatalf("Error adding batch transactions: %v", err)
	}
	
	// Verify 100 transactions were added
	if len(bc.TransactionPool.Transactions) != 100 {
		t.Errorf("Expected 100 transactions in pool, got %d", len(bc.TransactionPool.Transactions))
	}
	
	// Try to add a block - it should only process 5 transactions plus reward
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
	
	// After adding a block, pool should have 95 transactions left (100 - 5 processed + 0 added)
	if len(bc.TransactionPool.Transactions) != 95 {
		t.Errorf("Expected 95 transactions in pool after block creation, got %d", len(bc.TransactionPool.Transactions))
	}
	
	// The new block should have 6 transactions: 5 from the pool + 1 reward
	newBlock := bc.Blocks[1] // Index 0 is genesis
	if len(newBlock.Data.Transactions) != 6 {
		t.Errorf("Expected 6 transactions in new block (5 from pool + 1 reward), got %d", len(newBlock.Data.Transactions))
	}
	
	// The first transaction should be the reward transaction
	rewardTx := newBlock.Data.Transactions[0]
	if rewardTx.From != "System" || rewardTx.Value != 50.0 {
		t.Error("First transaction should be the reward transaction")
	}
	
	// The remaining 5 transactions should be from the pool
	for i := 1; i < len(newBlock.Data.Transactions); i++ {
		tx := newBlock.Data.Transactions[i]
		if tx.From == "System" {
			t.Errorf("Transaction %d should not be a system transaction", i)
		}
	}
	
	// Verify blockchain is still valid
	if !bc.IsChainValid() {
		t.Error("Blockchain should be valid after processing batch transactions")
	}
}

func TestMultipleBlocksFromBatch(t *testing.T) {
	// Create a new blockchain
	bc := NewBlockchain()
	
	// Add 100 transactions
	err := bc.AddBatchTransactions()
	if err != nil {
		t.Fatalf("Error adding batch transactions: %v", err)
	}
	
	// Add multiple blocks to process all transactions in batches of 5
	for i := 0; i < 20; i++ { // 100/5 = 20 blocks needed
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
			t.Fatalf("Error adding block %d: %v", i+1, err)
		}
		
		// Calculate expected transactions remaining in pool
		expectedPoolSize := 100 - ((i + 1) * 5)
		if len(bc.TransactionPool.Transactions) != expectedPoolSize {
			t.Errorf("Expected %d transactions in pool after block %d, got %d", 
				expectedPoolSize, i+1, len(bc.TransactionPool.Transactions))
		}
		
		// Verify the block has the right number of transactions
		newBlock := bc.Blocks[i+1] // +1 because genesis is at index 0
		expectedTxCount := 6 // 5 from pool + 1 reward (or fewer if this is the last block)
		if len(newBlock.Data.Transactions) != expectedTxCount {
			t.Errorf("Expected %d transactions in block %d, got %d", 
				expectedTxCount, i+1, len(newBlock.Data.Transactions))
		}
	}
	
	// After 20 blocks, transaction pool should be empty
	if len(bc.TransactionPool.Transactions) != 0 {
		t.Errorf("Expected transaction pool to be empty after 20 blocks, got %d transactions", 
			len(bc.TransactionPool.Transactions))
	}
	
	// Verify blockchain is still valid
	if !bc.IsChainValid() {
		t.Error("Blockchain should be valid after processing all batch transactions")
	}
	
	// Total blocks should be 21 (genesis + 20 blocks)
	if len(bc.Blocks) != 21 {
		t.Errorf("Expected 21 total blocks (genesis + 20), got %d", len(bc.Blocks))
	}
}

func TestBlockWithLessThanFiveTransactions(t *testing.T) {
	// Create a new blockchain
	bc := NewBlockchain()

	// Fund the sender addresses with initial coins
	var fundedSenderAddresses []string
	var senderPrivateKeys []*rsa.PrivateKey

	// Add only 3 transactions
	for i := 0; i < 3; i++ {
		senderKeyPair, err := GenerateKeyPair()
		if err != nil {
			t.Fatalf("Error generating key pair: %v", err)
		}

		senderAddress, err := GetAccountAddressFromPublicKey(senderKeyPair.PublicKey)
		if err != nil {
			t.Fatalf("Error getting sender address: %v", err)
		}

		// Fund the sender address
		bc.AddFundingTransaction(senderAddress, 50.0) // Give enough funds for the transaction
		fundedSenderAddresses = append(fundedSenderAddresses, senderAddress)
		senderPrivateKeys = append(senderPrivateKeys, senderKeyPair.PrivateKey)

		recipientKeyPair, err := GenerateKeyPair()
		if err != nil {
			t.Fatalf("Error generating key pair: %v", err)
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

	// Add a block - it should process all 3 transactions plus reward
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

	// After adding a block, pool should be empty (3 < 5, so all 3 were processed)
	if len(bc.TransactionPool.Transactions) != 0 {
		t.Errorf("Expected 0 transactions in pool after block creation, got %d", len(bc.TransactionPool.Transactions))
	}

	// The new block should have 4 transactions: 3 from the pool + 1 reward
	newBlock := bc.Blocks[1] // Index 0 is genesis
	if len(newBlock.Data.Transactions) != 4 {
		t.Errorf("Expected 4 transactions in new block (3 from pool + 1 reward), got %d", len(newBlock.Data.Transactions))
	}

	// Verify blockchain is still valid
	if !bc.IsChainValid() {
		t.Error("Blockchain should be valid after processing few transactions")
	}
}