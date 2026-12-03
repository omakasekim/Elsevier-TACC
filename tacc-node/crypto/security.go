package crypto

// Transaction signatures use ML-DSA-65 (FIPS 204, post-quantum), from Go's standard library.
//
// An account address is the hex SHA-256 of the account's ML-DSA-65 public key (64 hex characters). A transaction
// carries the sender's public key; it is valid only if that key hashes to the sender address and the signature,
// made under the context TxSignatureContext, verifies over TxSigningMessage.

import (
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// TxSignatureContext separates TACC transaction signatures from any other use of the same key (FIPS 204 context).
const TxSignatureContext = "TACC-TX-v2"

// PublicKeyHexLen and SignatureHexLen are the hex lengths of an ML-DSA-65 public key and signature.
const (
	PublicKeyHexLen = 2 * mldsa.MLDSA65PublicKeySize
	SignatureHexLen = 2 * mldsa.MLDSA65SignatureSize
)

var txOptions = &mldsa.Options{Context: TxSignatureContext}

// GenerateKeyPair returns a fresh ML-DSA-65 key and its address.
func GenerateKeyPair() (*mldsa.PrivateKey, string, error) {
	priv, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return nil, "", fmt.Errorf("generating ML-DSA-65 key: %w", err)
	}
	return priv, AddressFromPublicKey(priv.PublicKey().Bytes()), nil
}

// AddressFromPublicKey is the hex SHA-256 of an encoded ML-DSA-65 public key.
func AddressFromPublicKey(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:])
}

// PublicKeyHex is the hex encoding of priv's public key, as a transaction's public_key field carries it.
func PublicKeyHex(priv *mldsa.PrivateKey) string {
	return hex.EncodeToString(priv.PublicKey().Bytes())
}

// TxSigningMessage is the exact text a transaction signature covers. The nonce makes every signed transfer
// unique, so it can be applied only once.
func TxSigningMessage(sender, receiver string, amount uint64, data string, gasPrice, nonce uint64) string {
	return fmt.Sprintf("%s|%s|%d|%s|%d|%d", sender, receiver, amount, data, gasPrice, nonce)
}

// SignTransaction signs msg with priv and returns the hex signature.
func SignTransaction(priv *mldsa.PrivateKey, msg string) (string, error) {
	sig, err := priv.Sign(nil, []byte(msg), txOptions)
	if err != nil {
		return "", fmt.Errorf("signing transaction: %w", err)
	}
	return hex.EncodeToString(sig), nil
}

// VerifySignature reports whether sigHex is a valid ML-DSA-65 signature over msg by the key publicKeyHex, and that
// key belongs to address. Any malformed input is rejected.
func VerifySignature(address, publicKeyHex, msg, sigHex string) bool {
	if len(publicKeyHex) != PublicKeyHexLen || len(sigHex) != SignatureHexLen {
		return false
	}
	pubBytes, err := hex.DecodeString(publicKeyHex)
	if err != nil {
		return false
	}
	if AddressFromPublicKey(pubBytes) != address {
		return false
	}
	sig, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	pub, err := mldsa.NewPublicKey(mldsa.MLDSA65(), pubBytes)
	if err != nil {
		return false
	}
	return mldsa.Verify(pub, []byte(msg), sig, txOptions) == nil
}
