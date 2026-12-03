package main

import (
	"bytes"
	"crypto/mldsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"tacc-node/consensus"
	"tacc-node/crypto"
	"tacc-node/types"
)

func signedTransfer(t *testing.T, amount uint64) (types.Transaction, string) {
	t.Helper()
	priv, addr, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	return signTransfer(t, priv, amount, 0), addr
}

func signTransfer(t *testing.T, priv *mldsa.PrivateKey, amount, nonce uint64) types.Transaction {
	t.Helper()
	pub := priv.PublicKey().Bytes()
	tx := types.Transaction{Sender: crypto.AddressFromPublicKey(pub), Receiver: "bob", Amount: amount, Data: "rent", GasPrice: 1, Nonce: nonce, PublicKey: crypto.PublicKeyHex(priv)}
	sig, err := crypto.SignTransaction(priv, crypto.TxSigningMessage(tx.Sender, tx.Receiver, tx.Amount, tx.Data, tx.GasPrice, tx.Nonce))
	if err != nil {
		t.Fatal(err)
	}
	tx.Signature = sig
	return tx
}

func submit(t *testing.T, tx types.Transaction) int {
	t.Helper()
	body, err := json.Marshal(tx)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handleSubmit(rec, httptest.NewRequest(http.MethodPost, "/submit", bytes.NewReader(body)))
	return rec.Code
}

// Only a transaction signed (ML-DSA-65) by the key behind the sender address is accepted and executed.
func TestSubmitRequiresAPostQuantumSignature(t *testing.T) {
	engine = consensus.NewEngine("node-test", nil, "tacc", 0.20, 1e-9, filepath.Join(t.TempDir(), "n.csv"))
	t.Cleanup(func() { engine = nil })

	tx, addr := signedTransfer(t, 100)
	engine.Balances[addr] = 1_000

	unsigned := tx
	unsigned.Signature = ""
	tampered := tx
	tampered.Amount = 900
	keyless := tx
	keyless.PublicKey = ""
	other, _ := signedTransfer(t, 100)
	stolen := other
	stolen.Sender = addr // someone else's valid signature, presented for this address
	for name, bad := range map[string]types.Transaction{"unsigned": unsigned, "tampered amount": tampered, "no public key": keyless, "another key": stolen} {
		if code := submit(t, bad); code != http.StatusBadRequest {
			t.Fatalf("%s: /submit = %d, want 400", name, code)
		}
	}
	if code := submit(t, tx); code != http.StatusOK {
		t.Fatalf("genuine: /submit = %d, want 200", code)
	}
	applied, dropped := engine.Execute()
	if applied != 1 || dropped != 0 {
		t.Fatalf("Execute applied=%d dropped=%d, want 1 and 0", applied, dropped)
	}
	if got := engine.Balances[addr]; got != 1_000-100-(21+4) {
		t.Fatalf("sender balance = %d", got)
	}
	if engine.Balances["bob"] != 100 {
		t.Fatalf("receiver balance = %d", engine.Balances["bob"])
	}
}

// Transactions that reach the mempool without going through /submit are checked again before execution.
func TestExecuteDropsUnsignedTransactions(t *testing.T) {
	eng := consensus.NewEngine("node-test", nil, "tacc", 0.20, 1e-9, filepath.Join(t.TempDir(), "n.csv"))
	tx, addr := signedTransfer(t, 10)
	eng.Balances[addr] = 1_000
	forged := tx
	forged.Receiver = "mallory"
	eng.AddTx(forged)
	eng.AddTx(types.Transaction{Sender: addr, Receiver: "mallory", Amount: 10, Signature: "valid-sig"})
	eng.AddTx(tx)
	applied, dropped := eng.Execute()
	if applied != 1 || dropped != 2 || eng.Balances["mallory"] != 0 {
		t.Fatalf("applied=%d dropped=%d mallory=%d", applied, dropped, eng.Balances["mallory"])
	}
}

// A signed transfer applies once: resubmitting it, or injecting it into the mempool again, does nothing.
func TestSignedTransfersCannotBeReplayed(t *testing.T) {
	engine = consensus.NewEngine("node-test", nil, "tacc", 0.20, 1e-9, filepath.Join(t.TempDir(), "n.csv"))
	t.Cleanup(func() { engine = nil })
	priv, addr, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	engine.Balances[addr] = 1_000
	first := signTransfer(t, priv, 100, 0)

	if code := submit(t, first); code != http.StatusOK {
		t.Fatalf("first submission = %d", code)
	}
	engine.AddTx(first) // the same transfer arriving twice before execution
	if applied, dropped := engine.Execute(); applied != 1 || dropped != 1 {
		t.Fatalf("applied=%d dropped=%d, want 1 and 1", applied, dropped)
	}
	if code := submit(t, first); code != http.StatusBadRequest {
		t.Fatalf("replayed submission = %d, want 400", code)
	}
	engine.AddTx(first)
	if applied, dropped := engine.Execute(); applied != 0 || dropped != 1 {
		t.Fatalf("replay from the mempool: applied=%d dropped=%d", applied, dropped)
	}
	if engine.Balances["bob"] != 100 {
		t.Fatalf("bob received %d, want 100 exactly once", engine.Balances["bob"])
	}

	rec := httptest.NewRecorder()
	handleNonce(rec, httptest.NewRequest(http.MethodGet, "/nonce?address="+addr, nil))
	var got struct {
		Next uint64 `json:"next_nonce"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil || rec.Code != http.StatusOK || got.Next != 1 {
		t.Fatalf("/nonce = %d, next %d, err %v", rec.Code, got.Next, err)
	}
}

// A later nonce waits for the earlier ones, so transfers apply in order whatever order they arrive in.
func TestTransfersApplyInNonceOrder(t *testing.T) {
	eng := consensus.NewEngine("node-test", nil, "tacc", 0.20, 1e-9, filepath.Join(t.TempDir(), "n.csv"))
	priv, addr, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	eng.Balances[addr] = 1_000
	eng.AddTx(signTransfer(t, priv, 10, 1))
	if applied, _ := eng.Execute(); applied != 0 {
		t.Fatalf("nonce 1 applied before nonce 0")
	}
	eng.AddTx(signTransfer(t, priv, 20, 0))
	applied, _ := eng.Execute()
	if applied != 1 || eng.NextNonce(addr) != 1 {
		t.Fatalf("after nonce 0: applied=%d next=%d", applied, eng.NextNonce(addr))
	}
	if applied, _ := eng.Execute(); applied != 1 || eng.NextNonce(addr) != 2 || eng.Balances["bob"] != 30 {
		t.Fatalf("after nonce 1: applied=%d next=%d bob=%d", applied, eng.NextNonce(addr), eng.Balances["bob"])
	}
}
