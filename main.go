package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"rosecoin/blockchain"
)

func main() {
	fmt.Println("Starting Blockchain Implementation...")

	// Load blockchain from file if it exists, otherwise create new one
	bc, err := blockchain.LoadFromFileWithPool("blockchain.json")
	if err != nil {
		fmt.Printf("Could not load blockchain: %v, creating new blockchain\n", err)
		bc = blockchain.NewBlockchain()
		fmt.Printf("Genesis Block Created:\n")
		printBlock(bc.Blocks[0])
	} else {
		fmt.Printf("Loaded blockchain with %d blocks from file\n", len(bc.Blocks))
	}

	// Ensure the blockchain is saved before the program exits
	defer func() {
		err := bc.SaveToFileWithPool("blockchain.json")
		if err != nil {
			fmt.Printf("Error saving blockchain: %v\n", err)
		} else {
			fmt.Println("Blockchain saved to file successfully")
		}
	}()

	// Start CLI
	scanner := bufio.NewScanner(os.Stdin)
	for {
		showMenu()
		fmt.Print("Enter command: ")
		if !scanner.Scan() {
			break
		}

		text := strings.TrimSpace(scanner.Text())
		switch text {
		case "1":
			addBlockCLI(bc)
		case "2":
			viewChain(bc)
		case "3":
			validateChain(bc)
		case "4":
			addTransactionCLI(bc)
		case "5":
			viewTransactionPool(bc)
		case "6":
			generateAccountCLI()
		case "7":
			addBatchTransactionsCLI(bc)
		case "8":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid command. Please try again.")
		}
	}
}

func showMenu() {
	fmt.Println("\n--- Blockchain Menu ---")
	fmt.Println("1. Add new block")
	fmt.Println("2. View blockchain")
	fmt.Println("3. Validate blockchain")
	fmt.Println("4. Add transaction to pool")
	fmt.Println("5. View transaction pool")
	fmt.Println("6. Generate new account")
	fmt.Println("7. Add 100 transactions to pool")
	fmt.Println("8. Exit")
	fmt.Println("-----------------------")
}

func addBlockCLI(bc *blockchain.Blockchain) {
	// In a real implementation, the miner address would come from the mining software
	// For this demo, we'll use a default miner address and generate a key pair
	minerAddress := "miner_123456789"

	// Generate a key pair for the miner
	minerKeyPair, err := blockchain.GenerateKeyPair()
	if err != nil {
		fmt.Printf("Error generating key pair for miner: %v\n", err)
		return
	}

	// Mine a new block with transactions from the pool and reward to the miner
	err = bc.AddBlock(minerAddress, minerKeyPair.PrivateKey)
	if err != nil {
		fmt.Printf("Error adding block: %v\n", err)
		return
	}

	fmt.Printf("New block added to the chain with 50 coin reward to miner: %s\n", minerAddress)
	if len(bc.Blocks) > 0 {
		printBlock(bc.Blocks[len(bc.Blocks)-1])
	}
}

func viewChain(bc *blockchain.Blockchain) {
	fmt.Printf("\n--- Blockchain ---\n")
	for _, block := range bc.Blocks {
		printBlock(block)
		fmt.Println(strings.Repeat("-", 30))
	}
}

func printBlock(block *blockchain.Block) {
	fmt.Printf("Index: %d\n", block.Header.Index)
	fmt.Printf("Timestamp: %d\n", block.Header.Timestamp)
	fmt.Printf("Previous Hash: %s\n", block.Header.PrevHash)
	fmt.Printf("Hash: %s\n", block.Header.Hash)
	fmt.Printf("Nonce: %d\n", block.Header.Nonce)

	// Safely display signature
	signatureDisplay := block.Header.Signature
	if len(signatureDisplay) > 16 {
		signatureDisplay = signatureDisplay[:16] + "..."
	} else if signatureDisplay == "" {
		signatureDisplay = "N/A"
	}
	fmt.Printf("Signature: %s\n", signatureDisplay)

	fmt.Printf("Transactions:\n")
	for _, tx := range block.Data.Transactions {
		txSignatureDisplay := tx.Signature
		if len(txSignatureDisplay) > 8 {
			txSignatureDisplay = txSignatureDisplay[:8]
		} else if txSignatureDisplay == "" {
			txSignatureDisplay = "N/A"
		}
		fmt.Printf("  - ID: %s, From: %s, To: %s, Value: %.2f, Timestamp: %d, Signature: %s\n",
			tx.ID, tx.From, tx.To, tx.Value, tx.Timestamp, txSignatureDisplay)
	}
}

func addTransactionCLI(bc *blockchain.Blockchain) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter sender address: ")
	from, _ := reader.ReadString('\n')
	from = strings.TrimSpace(from)

	fmt.Print("Enter recipient address: ")
	to, _ := reader.ReadString('\n')
	to = strings.TrimSpace(to)

	fmt.Print("Enter amount: ")
	amountStr, _ := reader.ReadString('\n')
	amountStr = strings.TrimSpace(amountStr)

	amount := 0.0
	fmt.Sscanf(amountStr, "%f", &amount)

	// For this demo, we'll create a temporary key pair for the sender
	// In a real system, the user would provide their private key
	keyPair, err := blockchain.GenerateKeyPair()
	if err != nil {
		fmt.Printf("Error generating key pair: %v\n", err)
		return
	}

	err = bc.AddTransactionToPool(from, to, amount, keyPair.PrivateKey)
	if err != nil {
		fmt.Printf("Error adding transaction to pool: %v\n", err)
		return
	}

	fmt.Printf("Transaction added to pool: %s -> %s, Amount: %.2f\n", from, to, amount)
}

func viewTransactionPool(bc *blockchain.Blockchain) {
	transactions := bc.TransactionPool.Transactions
	if len(transactions) == 0 {
		fmt.Println("Transaction pool is empty")
		return
	}

	fmt.Printf("Transaction Pool (%d transactions):\n", len(transactions))
	for _, tx := range transactions {
		fmt.Printf("  - ID: %s, From: %s, To: %s, Value: %.2f, Timestamp: %d, Signature: %s\n",
			tx.ID, tx.From, tx.To, tx.Value, tx.Timestamp, tx.Signature[:8]) // Show only first 8 chars of signature
	}
}

func generateAccountCLI() {
	// Generate a new key pair for the user
	keyPair, err := blockchain.GenerateKeyPair()
	if err != nil {
		fmt.Printf("Error generating key pair: %v\n", err)
		return
	}

	// Generate account address from the public key
	accountAddress, err := blockchain.GetAccountAddressFromPublicKey(keyPair.PublicKey)
	if err != nil {
		fmt.Printf("Error generating account address: %v\n", err)
		return
	}

	// Display the account information
	fmt.Printf("New account generated:\n")
	fmt.Printf("Account Address: %s\n", accountAddress[:16]+"...") // Show first 16 chars of address
	fmt.Printf("Public Key: %s\n", "Available (not shown for security)")
	fmt.Printf("Private Key: %s\n", "Available (not shown for security)")

	// Also show the first 32 characters of the address as the full identifier
	fmt.Printf("Full Address (first 32 chars): %s\n", accountAddress[:32])
}

func addBatchTransactionsCLI(bc *blockchain.Blockchain) {
	fmt.Println("Adding 100 transactions to the pool...")

	err := bc.AddBatchTransactions()
	if err != nil {
		fmt.Printf("Error adding batch transactions: %v\n", err)
		return
	}

	fmt.Printf("Successfully added 100 transactions to the pool!\n")
	fmt.Printf("Current transaction pool size: %d\n", len(bc.TransactionPool.Transactions))
}

func validateChain(bc *blockchain.Blockchain) {
	isValid := bc.IsChainValid()
	if isValid {
		fmt.Println("Blockchain is valid!")
	} else {
		fmt.Println("Blockchain is NOT valid!")
	}
}