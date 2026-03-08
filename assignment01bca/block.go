package assignment01bca

import (
	"strconv"
	"time"
)

const timeFormat = "2006-01-02T15:04:05.999999999Z07:00"

func buildBlockDataString(index int, timestamp time.Time, transaction string, nonce int, previousHash string) string {
	return transaction + strconv.Itoa(nonce) + previousHash + strconv.Itoa(index) + timestamp.Format(timeFormat)
}

type block struct {
	index        int
	timestamp    time.Time
	transaction  string
	nonce        int
	previousHash string
	hash         string
}

const genesisTransaction = "Genesis Block - 441"

const genesisNonce = 9

func newGenesisBlock() *block {
	b := &block{
		index:        0,
		timestamp:    time.Now(),
		transaction:  genesisTransaction,
		nonce:        genesisNonce,
		previousHash: "0",
	}
	b.hash = b.createHash()
	return b
}

func (b *block) dataToHashString() string {
	return buildBlockDataString(b.index, b.timestamp, b.transaction, b.nonce, b.previousHash)
}

func (b *block) createHash() string {
	return CalculateHash(b.dataToHashString())
}

