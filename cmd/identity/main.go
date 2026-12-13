// Команда identity выдаёт локальные сертификаты в отдельные тома Compose.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"os"
	"time"

	"github.com/bypara/PickMe2/internal/platform"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	names := append([]string{"gateway"}, platform.Services...)
	// Сохраняем секреты шифрования при обновлении сертификатов и перезапусках.
	renew := false
	for _, name := range names {
		dir := "/keys/" + name + "/"
		for _, file := range []string{"cert", "key", "ca"} {
			if _, err := os.Stat(dir + file); err != nil {
				renew = true
			}
		}
		if name == "email" || name == "verification" || name == "sessions" {
			if _, err := os.Stat(dir + "secret"); os.IsNotExist(err) {
				secret := make([]byte, 32)
				_, err = rand.Read(secret)
				must(err)
				save(dir+"secret", secret)
			}
		}
	}
	if !renew {
		return
	}
	now := time.Now()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(3, 0, 0), BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign}
	ca.Subject.CommonName = "PickMe2 local"
	pub, signer, err := ed25519.GenerateKey(rand.Reader)
	must(err)
	root, err := x509.CreateCertificate(rand.Reader, ca, ca, pub, signer)
	must(err)
	for i, name := range names {
		dir := "/keys/" + name + "/"
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		must(err)
		leaf := &x509.Certificate{SerialNumber: big.NewInt(int64(i + 2)), DNSNames: []string{name}, NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth}}
		der, err := x509.CreateCertificate(rand.Reader, leaf, ca, pub, signer)
		must(err)
		key, err := x509.MarshalPKCS8PrivateKey(priv)
		must(err)
		save(dir+"ca", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: root}))
		save(dir+"key", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}))
		save(dir+"cert", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	}
}

func save(path string, data []byte) {
	must(os.WriteFile(path+".tmp", data, 0600))
	must(os.Chown(path+".tmp", 65532, 65532))
	must(os.Rename(path+".tmp", path))
}
