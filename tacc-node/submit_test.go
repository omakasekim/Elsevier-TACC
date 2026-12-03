package main

import (
	"bytes"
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
	tx := types.Transaction{Sender: addr, Receiver: "bob", Amount: amount, Data: "rent", GasPrice: 1, PublicKey: crypto.PublicKeyHex(priv)}
	tx.Signature, err = crypto.SignTransaction(priv, crypto.TxSigningMessage(tx.Sender, tx.Receiver, tx.Amount, tx.Data, tx.GasPrice))
	if err != nil {
		t.Fatal(err)
	}
	return tx, addr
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
