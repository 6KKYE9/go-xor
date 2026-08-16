# go-xor

一个轻量的异或（XOR）编解码。用同一个 key 循环逐字节异或，加密解密是同一个动作，结果再 base64 一下，方便贴到终端或者存进文本文件。

说清楚：这就是个"别让人一眼看懂"的混淆，不是加密算法，key 短或者明文有规律的很容易被人反推。临时藏一下配置、做个 CTF 小题够用，别拿它保护真机密。

## 装

```bash
go build -o xor ./cmd/xor
```

## 用

```bash
echo "hello world" | ./xor -key mykey
# 一串 base64

echo "hello world" | ./xor -key mykey | ./xor -key mykey -d
# hello world
```

参数：
- `-key`：循环异或用的密钥（必填）
- `-d`：解码模式（否则是编码）

## 当库用

```go
import "xor"

enc := xor.XOR("hello", "k")       // base64 串
dec, _ := xor.XORDecode(enc, "k")  // "hello"
```

## License

MIT
