package crypto

import (
	"crypto/mldsa"
	"strings"
	"testing"
)

func signedTx(t *testing.T) (priv *mldsa.PrivateKey, addr, pubHex, msg, sig string) {
	t.Helper()
	priv, addr, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	msg = TxSigningMessage(addr, "receiver", 42, "memo", 3, 0)
	sig, err = SignTransaction(priv, msg)
	if err != nil {
		t.Fatal(err)
	}
	return priv, addr, PublicKeyHex(priv), msg, sig
}

func TestTransactionSignatureRoundTrip(t *testing.T) {
	_, addr, pub, msg, sig := signedTx(t)
	if len(addr) != 64 || len(pub) != PublicKeyHexLen || len(sig) != SignatureHexLen {
		t.Fatalf("unexpected sizes: address %d, public key %d, signature %d", len(addr), len(pub), len(sig))
	}
	if !VerifySignature(addr, pub, msg, sig) {
		t.Fatal("a genuine signature was rejected")
	}
}

func TestTamperedTransactionsAreRejected(t *testing.T) {
	_, addr, pub, msg, sig := signedTx(t)
	if VerifySignature(addr, pub, TxSigningMessage(addr, "receiver", 4200, "memo", 3, 0), sig) {
		t.Fatal("a changed amount was accepted")
	}
	flipped := []byte(sig)
	if flipped[10] == '0' {
		flipped[10] = '1'
	} else {
		flipped[10] = '0'
	}
	if VerifySignature(addr, pub, msg, string(flipped)) {
		t.Fatal("a changed signature was accepted")
	}
	if VerifySignature(addr, pub, TxSigningMessage(addr, "receiver", 42, "memo", 3, 1), sig) {
		t.Fatal("a signature was accepted for another nonce")
	}
	if VerifySignature(addr, pub, msg, sig[:len(sig)-2]) || VerifySignature(addr, pub, msg, "") {
		t.Fatal("a truncated or missing signature was accepted")
	}
}

func TestAnotherKeyCannotSpendFromAnAddress(t *testing.T) {
	_, addr, _, msg, _ := signedTx(t)
	other, _, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	// The attacker signs with their own key and presents it for the victim's address.
	forged, err := SignTransaction(other, msg)
	if err != nil {
		t.Fatal(err)
	}
	if VerifySignature(addr, PublicKeyHex(other), msg, forged) {
		t.Fatal("a key that does not hash to the sender address was accepted")
	}
}

func TestSignatureContextIsBound(t *testing.T) {
	priv, addr, pub, msg, _ := signedTx(t)
	bare, err := priv.Sign(nil, []byte(msg), &mldsa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if VerifySignature(addr, pub, msg, strings.ToLower(hexString(bare))) {
		t.Fatal("a signature without the TACC context was accepted")
	}
}

func hexString(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 2*len(b))
	for i, c := range b {
		out[2*i] = digits[c>>4]
		out[2*i+1] = digits[c&0x0f]
	}
	return string(out)
}
