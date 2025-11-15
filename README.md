# Blockchain Implementation

A comprehensive blockchain implementation in Go that demonstrates core blockchain concepts including distributed ledger technology, cryptographic hashing, digital signatures, UTXO model, and Merkle trees.

## Features

- ✅ **Blockchain Architecture**: Complete blockchain with blocks, transactions, and validation
- ✅ **Digital Signatures**: RSA-SHA256 digital signatures for transaction and block authentication
- ✅ **UTXO Model**: Unspent Transaction Output model for secure transaction validation
- ✅ **Merkle Trees**: Merkle root calculation for efficient transaction verification
- ✅ **Proof of Work**: Mining mechanism with configurable difficulty
- ✅ **Data Persistence**: Automatic blockchain saving and loading from files
- ✅ **Transaction Pool**: Pending transaction management system
- ✅ **Account Generation**: RSA key pair generation with address derivation

## Project Structure

```
blockchain/
├── blockchain.go     # Main blockchain structure and functions
├── block.go          # Block and transaction definitions
├── crypto.go         # Cryptographic functions (RSA, signatures)
├── blockchain_test.go # Blockchain unit tests
├── batch_test.go     # Batch transaction tests
├── persistence_test.go # Persistence tests
├── signature_test.go # Signature tests
├── utxo_test.go      # UTXO tests
└── merkle_test.go    # Merkle tree tests
main.go               # CLI interface and main application
```

## Architecture Components

### Core Data Structures

- **Block**: Contains header and transaction data
- **Transaction**: Represents a single transaction with from/to addresses and value
- **BlockHeader**: Metadata including index, timestamp, hashes, and Merkle root
- **UTXO**: Unspent Transaction Output model for balance tracking
- **MerkleTree**: Efficient transaction verification structure

### Key Functions

- `AddBlock()`: Creates new blocks with up to 5 transactions from the pool
- `AddTransactionToPool()`: Adds and validates transactions to the transaction pool
- `CalculateMerkleRoot()`: Computes Merkle root for transactions
- `ValidateTransaction()`: Verifies transaction signatures and sender balances
- `IsChainValid()`: Validates the integrity of the entire blockchain

## Getting Started

### Prerequisites

- Go version 1.25 or higher

### Installation

```bash
# Clone the repository
git clone <your-repo-url>
cd BlockChain

# Build the project
go build

# Run the application
go run main.go
```

### Usage

On startup, the program presents an interactive menu:

```
--- Blockchain Menu ---
1. Add new block
2. View blockchain
3. Validate blockchain
4. Add transaction to pool
5. View transaction pool
6. Generate new account
7. Add 100 transactions to pool
8. Exit
-----------------------
```

#### Menu Options

1. **Add new block**: Mines a new block with up to 5 transactions from the pool and 50 coin mining reward
2. **View blockchain**: Displays all blocks in the chain with detailed information
3. **Validate blockchain**: Checks the integrity of the blockchain
4. **Add transaction to pool**: Manually add a signed transaction to the transaction pool
5. **View transaction pool**: Shows pending transactions waiting to be mined
6. **Generate new account**: Creates a new RSA key pair and derives an account address
7. **Add 100 transactions to pool**: Automatically generates 100 transactions with random key pairs

### Transaction Flow

1. Transactions are signed with RSA private keys
2. Before addition to pool, transactions are validated for sufficient sender balance using UTXO system
3. When mining a block, up to 5 transactions are selected from the pool
4. Each block includes a 50 coin reward transaction to the miner
5. All transactions in the block have their UTXOs created/consumed according to the UTXO model
6. Merkle root is calculated for all transactions in the block

## Security Features

### Digital Signatures
- Each transaction is signed with the sender's RSA private key
- Block signatures ensure miner identity and block authenticity
- Signature verification prevents unauthorized transactions

### UTXO Model
- Prevents double-spending by tracking unspent outputs
- Ensures transaction validity by checking available funds
- Maintains account balances through unspent transaction outputs

### Cryptographic Hashing
- SHA256-SHA256 used for all hashing operations (Bitcoin-style)
- Block hashes link blocks together for chain integrity
- Merkle trees provide efficient transaction verification

### Proof of Work
- Configurable mining difficulty
- Hash-based mining to prevent spam
- Consensus mechanism ensuring distributed trust

## Technical Details

### Merkle Tree Implementation
- Efficient binary tree structure for transaction verification
- Handles any number of transactions with proper padding
- Root stored in block header for transaction integrity

### Persistence
- Blockchain and transaction pool saved to JSON file (`blockchain.json`)
- Automatically loads existing blockchain on startup
- Preserves UTXO state across sessions

### UTXO Handling
- Proper tracking of coin ownership and spending
- Change transactions created when excess funds exist
- Prevents double-spending attacks

## Testing

The project includes comprehensive tests for all major components:

- Blockchain creation and validation
- Transaction signing and verification
- UTXO model functionality
- Merkle tree calculation and verification
- Batch transaction processing
- Data persistence
- Signature validation

Run all tests with:
```bash
go test ./blockchain -v
```

## Example Workflow

1. Start the application
2. Generate new accounts using option 6
3. Add transactions to the pool using option 4
4. Mine a new block (option 1) to include transactions
5. Validate the blockchain (option 3) to verify integrity
6. View the updated blockchain (option 2) to see new blocks

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Inspired by Bitcoin's design and architecture
- Based on fundamental blockchain principles
- Implements core concepts in a simplified educational format
```