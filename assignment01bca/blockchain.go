package assignment01bca

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

func CalculateHash(stringToHash string) string {
	h := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(h[:])
}

var blocks []*block

func init() {
	blocks = []*block{newGenesisBlock()}
}

func newBlock(transaction string, nonce int, previousHash string, index int) *block {
	b := &block{
		index:        index,
		timestamp:    time.Now(),
		transaction:  transaction,
		nonce:        nonce,
		previousHash: previousHash,
	}
	b.hash = b.createHash()
	return b
}

func NewBlock(transaction string, nonce int, previousHash string) *block {
	prevHash := previousHash
	if len(blocks) > 0 {
		prevHash = blocks[len(blocks)-1].hash
	}
	index := len(blocks)
	b := newBlock(transaction, nonce, prevHash, index)
	blocks = append(blocks, b)
	return b
}

func ListBlocks() {
	for i, b := range blocks {
		fmt.Println("---------- Block", i, "----------")
		fmt.Println("  Index:       ", b.index)
		fmt.Println("  Timestamp:   ", b.timestamp.Format(timeFormat))
		fmt.Println("  Transaction:", b.transaction)
		fmt.Println("  Nonce:      ", b.nonce)
		fmt.Println("  Prev Hash:  ", b.previousHash)
		fmt.Println("  Hash:       ", b.hash)
		fmt.Println()
	}
}

func ChangeBlock(index int, newTransaction string) bool {
	if index < 0 || index >= len(blocks) {
		fmt.Println("ChangeBlock: invalid index", index)
		return false
	}
	if index == 0 {
		fmt.Println("ChangeBlock: cannot change genesis block")
		return false
	}
	b := blocks[index]
	b.transaction = newTransaction
	b.hash = b.createHash()
	return true
}

func VerifyChain() bool {
	for i := 0; i < len(blocks); i++ {
		b := blocks[i]
		recomputed := b.createHash()
		if recomputed != b.hash {
			fmt.Printf("VerifyChain: block %d hash mismatch (stored %q vs recomputed %q)\n", i, b.hash, recomputed)
			return false
		}
		if i > 0 {
			prevHash := blocks[i-1].hash
			if b.previousHash != prevHash {
				fmt.Printf("VerifyChain: block %d previousHash mismatch (stored %q vs expected %q)\n", i, b.previousHash, prevHash)
				return false
			}
		}
	}
	return true
}
