package xor

import "encoding/base64"

// XOR 用 key 循环逐字节异或。加密解密同一函数（再异或一次还原）。
// 结果做 base64 编码，避免不可打印字符把终端搞乱。key 为空时直接返回原文。
func XOR(data, key string) string {
	if key == "" {
		return data
	}
	kb := []byte(key)
	db := []byte(data)
	for i := range db {
		db[i] ^= kb[i%len(kb)]
	}
	return base64.StdEncoding.EncodeToString(db)
}

// XORDecode 是 XOR 的逆：先把 base64 解回来再异或还原。
func XORDecode(encoded, key string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	if key == "" {
		return string(raw), nil
	}
	kb := []byte(key)
	for i := range raw {
		raw[i] ^= kb[i%len(kb)]
	}
	return string(raw), nil
}
