package cryptoutil

import (
	"crypto/mlkem"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// GenerateMLKEM768KeyPair generates a FIPS 203 ML-KEM-768 key pair and returns
// base64-encoded decapsulation seed (private) and encapsulation key (public).
func GenerateMLKEM768KeyPair() (privSeedB64, pubKeyB64 string, err error) {
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		return "", "", fmt.Errorf("generate mlkem-768 key: %w", err)
	}
	privSeedB64 = base64.StdEncoding.EncodeToString(dk.Bytes())
	pubKeyB64 = base64.StdEncoding.EncodeToString(dk.EncapsulationKey().Bytes())
	return privSeedB64, pubKeyB64, nil
}

// MLKEMEncapsulate768 generates a 32-byte shared secret (hex-encoded, ready for NewAESGCMFromHex)
// and its base64-encoded ML-KEM-768 ciphertext using the recipient's base64 public key.
func MLKEMEncapsulate768(pubKeyB64 string) (sharedSecretHex, kemCiphertextB64 string, err error) {
	pubBytes, err := base64.StdEncoding.DecodeString(pubKeyB64)
	if err != nil {
		return "", "", fmt.Errorf("decode mlkem-768 public key: %w", err)
	}
	ek, err := mlkem.NewEncapsulationKey768(pubBytes)
	if err != nil {
		return "", "", fmt.Errorf("parse mlkem-768 public key: %w", err)
	}
	sharedSecret, ciphertext := ek.Encapsulate()
	return hex.EncodeToString(sharedSecret), base64.StdEncoding.EncodeToString(ciphertext), nil
}

// MLKEMDecapsulate768 recovers the 32-byte shared secret (hex-encoded) from a base64 ML-KEM-768
// ciphertext using the recipient's base64 decapsulation seed.
func MLKEMDecapsulate768(privSeedB64, kemCiphertextB64 string) (sharedSecretHex string, err error) {
	privBytes, err := base64.StdEncoding.DecodeString(privSeedB64)
	if err != nil {
		return "", fmt.Errorf("decode mlkem-768 private seed: %w", err)
	}
	dk, err := mlkem.NewDecapsulationKey768(privBytes)
	if err != nil {
		return "", fmt.Errorf("parse mlkem-768 private seed: %w", err)
	}
	ctBytes, err := base64.StdEncoding.DecodeString(kemCiphertextB64)
	if err != nil {
		return "", fmt.Errorf("decode mlkem-768 ciphertext: %w", err)
	}
	sharedSecret, err := dk.Decapsulate(ctBytes)
	if err != nil {
		return "", fmt.Errorf("decapsulate mlkem-768 ciphertext: %w", err)
	}
	return hex.EncodeToString(sharedSecret), nil
}
