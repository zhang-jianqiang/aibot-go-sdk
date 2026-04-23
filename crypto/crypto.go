package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
)

func DecryptFile(encryptedData []byte, aesKey string) ([]byte, error) {
	if len(encryptedData) == 0 {
		return nil, errors.New("decryptFile: encryptedBuffer is empty or not provided")
	}
	if aesKey == "" {
		return nil, errors.New("decryptFile: aesKey must be a non-empty string")
	}

	key, err := base64.StdEncoding.DecodeString(aesKey)
	if err != nil {
		return nil, fmt.Errorf("decryptFile: invalid aesKey: %w", err)
	}

	if len(key) != 32 {
		return nil, fmt.Errorf("decryptFile: invalid aesKey length: expected 32, got %d", len(key))
	}

	iv := key[:16]

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("decryptFile: failed to create cipher: %w", err)
	}

	// AES-256-CBC: block size is 16, but SDK uses 32-byte block padding
	blockSize := 32
	decryptedPadded := make([]byte, len(encryptedData))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(decryptedPadded, encryptedData)

	padLen := int(decryptedPadded[len(decryptedPadded)-1])
	if padLen < 1 || padLen > blockSize || padLen > len(decryptedPadded) {
		return nil, fmt.Errorf("decryptFile: invalid PKCS#7 padding value: %d", padLen)
	}
	for i := len(decryptedPadded) - padLen; i < len(decryptedPadded); i++ {
		if decryptedPadded[i] != byte(padLen) {
			return nil, errors.New("decryptFile: invalid PKCS#7 padding: padding bytes mismatch")
		}
	}

	return decryptedPadded[:len(decryptedPadded)-padLen], nil
}
