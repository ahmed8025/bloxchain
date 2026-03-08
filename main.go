package main

import (
	"fmt"

	"assignment01bca/assignment01bca"
)

func main() {
	assignment01bca.NewBlock("Ahmed sends to irsam 441", 10, "")
	assignment01bca.NewBlock("irsam sends to ayan 441", 20, "")
	assignment01bca.NewBlock("ayan to inam", 30, "")

	fmt.Println("=== Blockchain ===")
	assignment01bca.ListBlocks()

	fmt.Println("=== Verify chain (before tamper) ===")
	if assignment01bca.VerifyChain() {
		fmt.Println("Blockchain is valid")
	} else {
		fmt.Println("Blockchain is INVALID")
	}

	fmt.Println("\n=== Tampering with block 1 ===")
	assignment01bca.ChangeBlock(1, "Ahmed to Ahsan (tampered)")
	fmt.Println("Tampered with block 1.")

	fmt.Println("\n=== Blockchain after tamper ===")
	assignment01bca.ListBlocks()

	fmt.Println("=== Verify chain (after tamper) ===")
	if assignment01bca.VerifyChain() {
		fmt.Println("Blockchain is valid")
	} else {
		fmt.Println("Blockchain is INVALID")
	}
}
