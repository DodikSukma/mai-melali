// Package utils provides QR code generation utilities for the Visit Service.
package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	// qrSize is the pixel dimension of the generated QR PNG image.
	qrSize = 256
	// codeAlphabet is the character set used for the random part of QR codes.
	codeAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	// codeRandomLen is the number of random characters appended after "mai-".
	codeRandomLen = 12
)

// GenerateQRCode generates a QR code image as a base64-encoded PNG data URI.
// The QR encodes the scan URL: {baseURL}/{code}.
// Size is qrSize×qrSize pixels with Medium error correction level.
func GenerateQRCode(code string, baseURL string) (string, error) {
	content := fmt.Sprintf("%s/%s", baseURL, code)

	pngBytes, err := qrcode.Encode(content, qrcode.Medium, qrSize)
	if err != nil {
		return "", fmt.Errorf("qrcode.Encode: %w", err)
	}

	b64 := base64.StdEncoding.EncodeToString(pngBytes)
	return "data:image/png;base64," + b64, nil
}

// GenerateUniqueCode generates a unique QR code identifier.
// Format: "mai-" followed by codeRandomLen cryptographically random alphanumeric chars.
// Example: "mai-k9xP2mNqR4vL"
func GenerateUniqueCode() string {
	result := make([]byte, codeRandomLen)
	alphabetLen := big.NewInt(int64(len(codeAlphabet)))

	for i := range result {
		n, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			// Fallback: use index as byte — should never happen in practice.
			result[i] = codeAlphabet[i%len(codeAlphabet)]
			continue
		}
		result[i] = codeAlphabet[n.Int64()]
	}

	return "mai-" + string(result)
}
