package data

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"services/lib/model"
)

func LoadBlock(data []byte) error {
	var block model.Block
	if err := json.Unmarshal(data, &block); err != nil {
		return err
	}

	if err := VerifyBlockHeader(block.Header); err != nil {
		return err
	}

	db := Client.Database(os.Getenv(envDatabase))

	return nil
}

func VerifyBlockHeader(header model.BlockHeader) error {
	pubKeyBytes, err := hex.DecodeString(header.Packer)
	if err != nil {
		return fmt.Errorf("fail to decode public key: %v", err)
	}
	if len(pubKeyBytes) != ed25519.PublicKeySize {
		return fmt.Errorf("invalid public key size: %d", len(pubKeyBytes))
	}

	sigBytes, err := hex.DecodeString(header.Signature)
	if err != nil {
		return fmt.Errorf("fail to decode signature: %v", err)
	}

	toVerify := struct {
		Hash         string `json:"hash"`
		PreviousHash string `json:"previousHash"`
		CreatedAt    string `json:"createdAt"`
		Packer       string `json:"packer"`
	}{
		Hash:         header.Hash,
		PreviousHash: header.PreviousHash,
		CreatedAt:    header.CreatedAt,
		Packer:       header.Packer,
	}

	data, err := json.Marshal(toVerify)
	if err != nil {
		return fmt.Errorf("fail to marshal data: %v", err)
	}

	isValid := ed25519.Verify(pubKeyBytes, data, sigBytes)
	if !isValid {
		return fmt.Errorf("block header signature verification failed")
	}

	return nil
}
