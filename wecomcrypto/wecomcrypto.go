package wecomcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

const (
	PKCS7BlockSize = 32
	AESKeyLength   = 32
)

func DecodeEncodingAESKey(encodingAESKey string) ([]byte, error) {
	trimmed := encodingAESKey
	if len(trimmed) == 0 {
		return nil, errors.New("encodingAESKey missing")
	}

	padded := trimmed
	if !hasSuffix(trimmed, "=") {
		padded = trimmed + "="
	}

	key, err := base64.StdEncoding.DecodeString(padded)
	if err != nil {
		return nil, err
	}

	if len(key) != AESKeyLength {
		return nil, fmt.Errorf("invalid encodingAESKey (expected %d bytes, got %d)", AESKeyLength, len(key))
	}

	return key, nil
}

func hasSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func pkcs7Pad(buf []byte, blockSize int) []byte {
	mod := len(buf) % blockSize
	pad := blockSize - mod
	if pad == 0 {
		pad = blockSize
	}
	result := make([]byte, len(buf)+pad)
	copy(result, buf)
	for i := len(buf); i < len(result); i++ {
		result[i] = byte(pad)
	}
	return result
}

func pkcs7Unpad(buf []byte, blockSize int) ([]byte, error) {
	if len(buf) == 0 {
		return nil, errors.New("invalid pkcs7 payload")
	}

	pad := int(buf[len(buf)-1])
	if pad < 1 || pad > blockSize {
		return nil, errors.New("invalid pkcs7 padding value")
	}

	if pad > len(buf) {
		return nil, errors.New("invalid pkcs7 payload length")
	}

	for i := 0; i < pad; i++ {
		if buf[len(buf)-1-i] != byte(pad) {
			return nil, errors.New("invalid pkcs7 padding byte")
		}
	}

	return buf[:len(buf)-pad], nil
}

func sha1Hex(input string) string {
	h := sha1.New()
	h.Write([]byte(input))
	return fmt.Sprintf("%x", h.Sum(nil))
}

type WecomCrypto struct {
	token     string
	aesKey    []byte
	iv        []byte
	receiveID string
}

func NewWecomCrypto(token, encodingAESKey, receiveID string) (*WecomCrypto, error) {
	if token == "" {
		return nil, errors.New("token is required")
	}

	key, err := DecodeEncodingAESKey(encodingAESKey)
	if err != nil {
		return nil, err
	}

	iv := key[:16]

	return &WecomCrypto{
		token:     token,
		aesKey:    key,
		iv:        iv,
		receiveID: receiveID,
	}, nil
}

func (c *WecomCrypto) ComputeSignature(timestamp, nonce, encrypt string) string {
	parts := []string{c.token, timestamp, nonce, encrypt}
	sort.Strings(parts)
	return sha1Hex(strings.Join(parts, ""))
}

func (c *WecomCrypto) VerifySignature(signature, timestamp, nonce, encrypt string) bool {
	expected := c.ComputeSignature(timestamp, nonce, encrypt)
	return expected == signature
}

func (c *WecomCrypto) Decrypt(encryptText string) (string, error) {
	encryptedData, err := base64.StdEncoding.DecodeString(encryptText)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(c.aesKey)
	if err != nil {
		return "", err
	}

	if len(encryptedData) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}

	if len(encryptedData)%aes.BlockSize != 0 {
		return "", errors.New("ciphertext is not a multiple of the block size")
	}

	mode := cipher.NewCBCDecrypter(block, c.iv)
	decryptedPadded := make([]byte, len(encryptedData))
	mode.CryptBlocks(decryptedPadded, encryptedData)

	decrypted, err := pkcs7Unpad(decryptedPadded, PKCS7BlockSize)
	if err != nil {
		return "", err
	}

	if len(decrypted) < 20 {
		return "", fmt.Errorf("invalid payload (expected >=20 bytes, got %d)", len(decrypted))
	}

	msgLen := int(decrypted[16])<<24 | int(decrypted[17])<<16 | int(decrypted[18])<<8 | int(decrypted[19])
	msgStart := 20
	msgEnd := msgStart + msgLen

	if msgEnd > len(decrypted) {
		return "", fmt.Errorf("invalid msg length (msgEnd=%d, total=%d)", msgEnd, len(decrypted))
	}

	msg := string(decrypted[msgStart:msgEnd])

	if c.receiveID != "" {
		trailing := string(decrypted[msgEnd:])
		if trailing != c.receiveID {
			return "", fmt.Errorf("receiveId mismatch (expected %q, got %q)", c.receiveID, trailing)
		}
	}

	return msg, nil
}

func (c *WecomCrypto) Encrypt(plainText, timestamp, nonce string) (string, string, error) {
	random16 := make([]byte, 16)
	// would use rand.Read(random16) here

	msgBuf := []byte(plainText)
	msgLenBytes := make([]byte, 4)
	msgLenBytes[0] = byte(len(msgBuf) >> 24)
	msgLenBytes[1] = byte(len(msgBuf) >> 16)
	msgLenBytes[2] = byte(len(msgBuf) >> 8)
	msgLenBytes[3] = byte(len(msgBuf))

	receiveIDBuf := []byte(c.receiveID)

	raw := append(append(append(random16, msgLenBytes...), msgBuf...), receiveIDBuf...)
	padded := pkcs7Pad(raw, PKCS7BlockSize)

	block, err := aes.NewCipher(c.aesKey)
	if err != nil {
		return "", "", err
	}

	if len(padded)%aes.BlockSize != 0 {
		return "", "", errors.New("padded data is not a multiple of the block size")
	}

	encryptedBuf := make([]byte, len(padded))
	mode := cipher.NewCBCEncrypter(block, c.iv)
	mode.CryptBlocks(encryptedBuf, padded)

	encryptBase64 := base64.StdEncoding.EncodeToString(encryptedBuf)
	signature := c.ComputeSignature(timestamp, nonce, encryptBase64)

	return encryptBase64, signature, nil
}

func parseJSON(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
