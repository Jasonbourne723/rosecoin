package blockchain

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"strconv"
)

// Transaction represents a single transaction in the blockchain
type Transaction struct {
	ID        string
	From      string
	To        string
	Value     float64
	Timestamp int64
	Signature string  // Digital signature for the transaction
	PublicKey string  // Public key of the sender for verification
}

// Create a hash for the transaction
func (tx *Transaction) SetID() {
	timestamp := strconv.FormatInt(tx.Timestamp, 10)
	record := tx.From + tx.To + strconv.FormatFloat(tx.Value, 'f', -1, 64) + timestamp
	h := sha256.New()
	h.Write([]byte(record))
	hashed := h.Sum(nil)
	tx.ID = hex.EncodeToString(hashed)
}

// SignTransaction signs the transaction with the sender's private key
func (tx *Transaction) SignTransaction(privateKey *rsa.PrivateKey) error {
	// Create the data to be signed (excluding signature and public key)
	timestamp := strconv.FormatInt(tx.Timestamp, 10)
	dataToSign := tx.From + tx.To + strconv.FormatFloat(tx.Value, 'f', -1, 64) + timestamp

	// Sign the data
	hashed := sha256.Sum256([]byte(dataToSign))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return err
	}

	// Encode the signature to hex string and store it
	tx.Signature = hex.EncodeToString(signature)

	// Store the public key for verification
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return err
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	tx.PublicKey = string(publicKeyPEM)

	return nil
}

// VerifyTransactionSignature verifies the transaction signature
func (tx *Transaction) VerifyTransactionSignature() (bool, error) {
	if tx.Signature == "" || tx.PublicKey == "" {
		return false, fmt.Errorf("missing signature or public key")
	}

	// Decode the signature from hex
	signature, err := hex.DecodeString(tx.Signature)
	if err != nil {
		return false, err
	}

	// Parse the public key
	publicKey, err := StringToPublicKey(tx.PublicKey)
	if err != nil {
		return false, err
	}

	// Create the data that was signed
	timestamp := strconv.FormatInt(tx.Timestamp, 10)
	dataToVerify := tx.From + tx.To + strconv.FormatFloat(tx.Value, 'f', -1, 64) + timestamp

	// Hash the data
	hashed := sha256.Sum256([]byte(dataToVerify))

	// Verify the signature
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signature)
	if err != nil {
		return false, err
	}

	return true, nil
}

// BlockData represents the data part of a block containing a list of transactions
type BlockData struct {
	Transactions []Transaction
}

// Block represents a block in the blockchain with separated header and data
type Block struct {
	Header BlockHeader
	Data   BlockData
}

// SignBlock signs the block with the miner's private key
func (b *Block) SignBlock(privateKey *rsa.PrivateKey) error {
	// Create a string representation of the block's important data for signing
	blockData := fmt.Sprintf("%d%d%s%d",
		b.Header.Index,
		b.Header.Timestamp,
		b.Header.PrevHash,
		b.Header.Nonce)

	// Also include transaction data
	for _, tx := range b.Data.Transactions {
		blockData += tx.ID
	}

	// Hash the block data
	hashed := sha256.Sum256([]byte(blockData))

	// Sign the hash
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return err
	}

	// Encode the signature to hex string and store it
	b.Header.Signature = hex.EncodeToString(signature)

	// Store the public key for verification
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return err
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	b.Header.PublicKey = string(publicKeyPEM)

	return nil
}

// VerifyBlockSignature verifies the block signature
func (b *Block) VerifyBlockSignature() (bool, error) {
	// If signature and public key are both empty, it might be a genesis block or special case
	if b.Header.Signature == "" && b.Header.PublicKey == "" {
		// For genesis block or other special blocks without signatures, return true
		// This assumes that unsigned blocks are handled by other validation logic
		return true, nil
	}

	// If only one of them is empty, that's an error
	if b.Header.Signature == "" || b.Header.PublicKey == "" {
		return false, fmt.Errorf("missing block signature or public key")
	}

	// Decode the signature from hex
	signature, err := hex.DecodeString(b.Header.Signature)
	if err != nil {
		return false, err
	}

	// Parse the public key
	publicKey, err := StringToPublicKey(b.Header.PublicKey)
	if err != nil {
		return false, err
	}

	// Create the same string representation of the block's data
	blockData := fmt.Sprintf("%d%d%s%d",
		b.Header.Index,
		b.Header.Timestamp,
		b.Header.PrevHash,
		b.Header.Nonce)

	// Also include transaction data
	for _, tx := range b.Data.Transactions {
		blockData += tx.ID
	}

	// Hash the data
	hashed := sha256.Sum256([]byte(blockData))

	// Verify the signature
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signature)
	if err != nil {
		return false, err
	}

	return true, nil
}

// BlockHeader represents the header of a block containing metadata
type BlockHeader struct {
	Index     int
	Timestamp int64
	PrevHash  string
	MerkleRoot string  // Merkle root of the transactions in the block
	Hash      string
	Nonce     int
	Signature string  // Digital signature of the block
	PublicKey string  // Public key of the miner for verification
}

// CalculateHash calculates the hash of the block
func (b *Block) CalculateHash() string {
	// Create a string representation of the transactions
	txString := ""
	for _, tx := range b.Data.Transactions {
		txString += tx.ID
	}

	record := strconv.Itoa(b.Header.Index) + strconv.FormatInt(b.Header.Timestamp, 10) + txString + b.Header.PrevHash + b.Header.MerkleRoot + strconv.Itoa(b.Header.Nonce)
	h := sha256.New()
	h.Write([]byte(record))
	hashed := h.Sum(nil)
	return hex.EncodeToString(hashed)
}

// MineBlock performs the proof of work to mine a new block
func (b *Block) MineBlock(difficulty int) {
	// Create a string with the specified difficulty of zeros
	target := ""
	for i := 0; i < difficulty; i++ {
		target += "0"
	}

	// Keep trying different nonces until we find a valid hash
	for {
		b.Header.Hash = b.CalculateHash()
		if b.Header.Hash[:difficulty] == target {
			// Found a valid hash, so we're done
			break
		}
		// Increment nonce to try a different hash
		b.Header.Nonce++
	}
}