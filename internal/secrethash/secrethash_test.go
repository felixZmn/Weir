package secrethash

import "testing"

func TestHashVerify(t *testing.T) {
	h, err := Hash("secret-value")
	if err != nil {
		t.Fatal(err)
	}
	if !Verify("secret-value", h) {
		t.Fatal("verify failed")
	}
	if Verify("other", h) {
		t.Fatal("unexpected verify")
	}
}

func TestRandomEditTokenLen(t *testing.T) {
	tok, err := RandomEditToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) != 57 {
		t.Fatalf("len=%d", len(tok))
	}
}
