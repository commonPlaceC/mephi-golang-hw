package security

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	_ "golang.org/x/crypto/ripemd160" // required for openpgp encryption
	"golang.org/x/crypto/openpgp"
	"golang.org/x/crypto/openpgp/armor"
)

type CardCipher struct {
	publicKey  string
	privateKey string
}

func NewCardCipher(publicKey, privateKey string) *CardCipher {
	return &CardCipher{
		publicKey:  publicKey,
		privateKey: privateKey,
	}
}

func (p *CardCipher) Encrypt(plaintext string) (string, error) {
	entityList, err := openpgp.ReadArmoredKeyRing(bytes.NewReader([]byte(p.publicKey)))
	if err != nil {
		return "", fmt.Errorf("read public key: %w", err)
	}

	var armoredBuf bytes.Buffer
	armorWriter, err := armor.Encode(&armoredBuf, "PGP MESSAGE", nil)
	if err != nil {
		return "", fmt.Errorf("armor encode: %w", err)
	}

	w, err := openpgp.Encrypt(armorWriter, entityList, nil, nil, nil)
	if err != nil {
		return "", fmt.Errorf("encrypt: %w", err)
	}

	if _, err = w.Write([]byte(plaintext)); err != nil {
		return "", fmt.Errorf("write plaintext: %w", err)
	}
	if err = w.Close(); err != nil {
		return "", fmt.Errorf("close encrypt writer: %w", err)
	}
	if err = armorWriter.Close(); err != nil {
		return "", fmt.Errorf("close armor writer: %w", err)
	}

	return armoredBuf.String(), nil
}

func (p *CardCipher) Decrypt(ciphertext string) (string, error) {
	entityList, err := openpgp.ReadArmoredKeyRing(bytes.NewReader([]byte(p.privateKey)))
	if err != nil {
		return "", fmt.Errorf("read private key: %w", err)
	}

	entity := entityList[0]
	passphrase := []byte("")
	entity.PrivateKey.Decrypt(passphrase)
	for _, subkey := range entity.Subkeys {
		subkey.PrivateKey.Decrypt(passphrase)
	}

	var reader io.Reader
	if strings.HasPrefix(ciphertext, "-----BEGIN") {
		block, err := armor.Decode(strings.NewReader(ciphertext))
		if err != nil {
			return "", fmt.Errorf("decode armor: %w", err)
		}
		reader = block.Body
	} else {
		reader = strings.NewReader(ciphertext)
	}

	md, err := openpgp.ReadMessage(reader, entityList, nil, nil)
	if err != nil {
		return "", fmt.Errorf("read message: %w", err)
	}

	plaintext, err := io.ReadAll(md.UnverifiedBody)
	if err != nil {
		return "", fmt.Errorf("read plaintext: %w", err)
	}

	return string(plaintext), nil
}
