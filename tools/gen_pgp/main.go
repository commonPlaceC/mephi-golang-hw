package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/openpgp"
	"golang.org/x/crypto/openpgp/armor"
)

func main() {
	entity, err := openpgp.NewEntity("rubank", "RuBank Dev", "rubank@local", nil)
	if err != nil {
		panic(err)
	}

	dir := filepath.Join("pgpkeys")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}

	var pubBuf bytes.Buffer
	pubWriter, err := armor.Encode(&pubBuf, openpgp.PublicKeyType, nil)
	if err != nil {
		panic(err)
	}
	if err = entity.Serialize(pubWriter); err != nil {
		panic(err)
	}
	pubWriter.Close()
	if err = os.WriteFile(filepath.Join(dir, "public.asc"), pubBuf.Bytes(), 0o644); err != nil {
		panic(err)
	}

	var privBuf bytes.Buffer
	privWriter, err := armor.Encode(&privBuf, openpgp.PrivateKeyType, nil)
	if err != nil {
		panic(err)
	}
	if err = entity.SerializePrivate(privWriter, nil); err != nil {
		panic(err)
	}
	privWriter.Close()
	if err = os.WriteFile(filepath.Join(dir, "private.asc"), privBuf.Bytes(), 0o600); err != nil {
		panic(err)
	}

	fmt.Println("PGP-ключи сохранены в pgpkeys/")
}
