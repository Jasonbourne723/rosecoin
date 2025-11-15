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
)

// KeyPair represents a public/private key pair
type KeyPair struct {
	PublicKey  *rsa.PublicKey
	PrivateKey *rsa.PrivateKey
}

// GenerateKeyPair generates a new RSA key pair
func GenerateKeyPair() (*KeyPair, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}

	publicKey := &privateKey.PublicKey

	return &KeyPair{
		PublicKey:  publicKey,
		PrivateKey: privateKey,
	}, nil
}

// SignData signs data with the private key
func (kp *KeyPair) SignData(data []byte) ([]byte, error) {
	// Create a SHA256 hash of the data
	hashed := sha256.Sum256(data)

	// Sign the hash with the private key
	signature, err := rsa.SignPKCS1v15(rand.Reader, kp.PrivateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return nil, err
	}

	return signature, nil
}

// VerifySignature verifies a signature with the public key
func (kp *KeyPair) VerifySignature(data []byte, signature []byte) error {
	// Create a SHA256 hash of the data
	hashed := sha256.Sum256(data)

	// Verify the signature with the public key
	err := rsa.VerifyPKCS1v15(kp.PublicKey, crypto.SHA256, hashed[:], signature)
	if err != nil {
		return err
	}

	return nil
}

// PublicKeyToString converts a public key to a string representation
func PublicKeyToString(publicKey *rsa.PublicKey) (string, error) {
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return "", err
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	return string(publicKeyPEM), nil
}

// PrivateKeyToString converts a private key to a string representation
func PrivateKeyToString(privateKey *rsa.PrivateKey) (string, error) {
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	return string(privateKeyPEM), nil
}

// StringToPublicKey converts a string representation back to a public key
func StringToPublicKey(publicKeyString string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(publicKeyString))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}

	return rsaPublicKey, nil
}

// StringToPrivateKey converts a string representation back to a private key
func StringToPrivateKey(privateKeyString string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(privateKeyString))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	return privateKey, nil
}

// GenerateAccountAddress generates an account address from a public key
func GenerateAccountAddress(publicKey *rsa.PublicKey) (string, error) {
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return "", err
	}

	// Create a hash of the public key to get a fixed-length address
	hash := sha256.Sum256(publicKeyBytes)

	// Return the hex representation of the hash as the account address
	return hex.EncodeToString(hash[:]), nil
}

// SignBlock signs the entire block with the miner's private key
func SignBlock(block *Block, privateKey *rsa.PrivateKey) ([]byte, error) {
	// Create a string representation of the block's important data
	blockData := fmt.Sprintf("%d%d%s%d",
		block.Header.Index,
		block.Header.Timestamp,
		block.Header.PrevHash,
		block.Header.Nonce)

	// Also include transaction data
	for _, tx := range block.Data.Transactions {
		blockData += tx.ID
	}

	// Hash the block data
	hashed := sha256.Sum256([]byte(blockData))

	// Sign the hash
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return nil, err
	}

	return signature, nil
}

// VerifyBlockSignature verifies the signature of a block using the miner's public key
func VerifyBlockSignature(block *Block, signature []byte, publicKey *rsa.PublicKey) error {
	// Create the same string representation of the block's data
	blockData := fmt.Sprintf("%d%d%s%d",
		block.Header.Index,
		block.Header.Timestamp,
		block.Header.PrevHash,
		block.Header.Nonce)

	// Also include transaction data
	for _, tx := range block.Data.Transactions {
		blockData += tx.ID
	}

	// Hash the block data
	hashed := sha256.Sum256([]byte(blockData))

	// Verify the signature
	err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signature)
	if err != nil {
		return err
	}

	return nil
}