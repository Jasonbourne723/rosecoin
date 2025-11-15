package blockchain

import (
	"testing"
	"time"
)

func TestBlockReward(t *testing.T) {
	// Create a new blockchain
	bc := NewBlockchain()

	// Create miner key pair
	minerKeyPair, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	minerAddress, err := GetAccountAddressFromPublicKey(minerKeyPair.PublicKey)
	if err != nil {
		t.Fatalf("Failed to get account address: %v", err)
	}

	// Add a block with a miner address and private key
	err = bc.AddBlock(minerAddress, minerKeyPair.PrivateKey)
	if err != nil {
		t.Fatalf("Failed to add block: %v", err)
	}

	// Check that the new block was added
	if len(bc.Blocks) != 2 {
		t.Errorf("Expected 2 blocks, got %d", len(bc.Blocks))
	}

	// Get the newly mined block
	newBlock := bc.Blocks[1]

	// Check that there's at least one transaction (the reward)
	if len(newBlock.Data.Transactions) == 0 {
		t.Error("Expected at least one transaction in the new block")
	}

	// Check that the first transaction is the reward transaction
	rewardTx := newBlock.Data.Transactions[0]
	if rewardTx.From != "System" {
		t.Errorf("Expected reward transaction from 'System', got '%s'", rewardTx.From)
	}

	if rewardTx.To != minerAddress {
		t.Errorf("Expected reward transaction to '%s', got '%s'", minerAddress, rewardTx.To)
	}

	if rewardTx.Value != 50.0 {
		t.Errorf("Expected reward value of 50.0, got %.2f", rewardTx.Value)
	}

	// Verify the blockchain is still valid
	if !bc.IsChainValid() {
		t.Error("Blockchain should be valid after adding a new block with reward")
	}
}

func TestTransactionValidation(t *testing.T) {
	bc := NewBlockchain()
	
	// Valid reward transaction
	validReward := Transaction{
		From:      "System",
		To:        "miner123",
		Value:     50.0,
		Timestamp: time.Now().Unix(),
	}
	validReward.SetID()
	
	if !bc.ValidateTransaction(validReward) {
		t.Error("Valid reward transaction should pass validation")
	}
	
	// Invalid reward transaction (wrong amount)
	invalidReward := Transaction{
		From:      "System",
		To:        "miner123",
		Value:     25.0, // Wrong amount
		Timestamp: time.Now().Unix(),
	}
	invalidReward.SetID()
	
	if bc.ValidateTransaction(invalidReward) {
		t.Error("Invalid reward transaction (wrong amount) should fail validation")
	}
}

func TestMultipleBlocksReward(t *testing.T) {
	bc := NewBlockchain()

	// Add multiple blocks with different miners
	minerKeyPair1, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate first key pair: %v", err)
	}

	minerKeyPair2, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate second key pair: %v", err)
	}

	miner1, err := GetAccountAddressFromPublicKey(minerKeyPair1.PublicKey)
	if err != nil {
		t.Fatalf("Failed to get first account address: %v", err)
	}

	miner2, err := GetAccountAddressFromPublicKey(minerKeyPair2.PublicKey)
	if err != nil {
		t.Fatalf("Failed to get second account address: %v", err)
	}

	// Add multiple blocks with different miners
	err = bc.AddBlock(miner1, minerKeyPair1.PrivateKey)
	if err != nil {
		t.Fatalf("Failed to add first block: %v", err)
	}

	err = bc.AddBlock(miner2, minerKeyPair2.PrivateKey)
	if err != nil {
		t.Fatalf("Failed to add second block: %v", err)
	}

	// Check that both blocks have reward transactions
	block1 := bc.Blocks[1]
	block2 := bc.Blocks[2]

	if len(block1.Data.Transactions) == 0 || len(block2.Data.Transactions) == 0 {
		t.Fatal("Both blocks should have transactions")
	}

	// Check rewards went to correct miners
	if block1.Data.Transactions[0].To != miner1 {
		t.Errorf("First block reward should go to %s, got %s", miner1, block1.Data.Transactions[0].To)
	}

	if block2.Data.Transactions[0].To != miner2 {
		t.Errorf("Second block reward should go to %s, got %s", miner2, block2.Data.Transactions[0].To)
	}

	// Check that both rewards are 50 coins
	if block1.Data.Transactions[0].Value != 50.0 {
		t.Errorf("First block reward should be 50.0, got %.2f", block1.Data.Transactions[0].Value)
	}

	if block2.Data.Transactions[0].Value != 50.0 {
		t.Errorf("Second block reward should be 50.0, got %.2f", block2.Data.Transactions[0].Value)
	}

	// Verify the blockchain is still valid
	if !bc.IsChainValid() {
		t.Error("Blockchain should be valid after adding multiple blocks with rewards")
	}
}