package xor

import "testing"

func TestXOR(t *testing.T) {
	key := "secret"
	plain := "hello world 123"
	enc := XOR(plain, key)
	if enc == plain {
		t.Errorf("XOR did not change input")
	}
	dec, err := XORDecode(enc, key)
	if err != nil {
		t.Fatalf("decode err: %v", err)
	}
	if dec != plain {
		t.Errorf("roundtrip=%q want %q", dec, plain)
	}
	// 空 key 不动
	if XOR(plain, "") != plain {
		t.Errorf("empty key should be noop")
	}
}
