package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"log"
	"os"

	"github.com/charmbracelet/ssh"
	gossh "golang.org/x/crypto/ssh"
)

const caKeyFile = "ca_key"

var caPublicKey gossh.PublicKey

// LoadOrGenerateCA loads the CA private key from caKeyFile, generating one if absent.
// The CA public key is used to validate admin certificates.
func LoadOrGenerateCA() gossh.Signer {
	if data, err := os.ReadFile(caKeyFile); err == nil {
		signer, err := gossh.ParsePrivateKey(data)
		if err == nil {
			caPublicKey = signer.PublicKey()
			log.Println("Loaded CA key from", caKeyFile)
			return signer
		}
	}

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		log.Fatal("generate CA key:", err)
	}
	signer, err := gossh.NewSignerFromKey(priv)
	if err != nil {
		log.Fatal("new signer:", err)
	}
	block, err := gossh.MarshalPrivateKey(priv, "ca key")
	if err != nil {
		log.Fatal("marshal CA key:", err)
	}
	if err := os.WriteFile(caKeyFile, pem.EncodeToMemory(block), 0600); err != nil {
		log.Fatal("save CA key:", err)
	}

	caPublicKey = signer.PublicKey()
	log.Println("Generated new CA key →", caKeyFile)
	log.Println("Sign an admin cert: ssh-keygen -s", caKeyFile, "-I admin -n admin <pubkey>")
	return signer
}

// IsAdminCert returns true if key is a valid user certificate signed by the CA.
func IsAdminCert(key ssh.PublicKey) bool {
	cert, ok := key.(*gossh.Certificate)
	if !ok || cert.CertType != gossh.UserCert {
		return false
	}

	checker := &gossh.CertChecker{
		IsUserAuthority: func(auth gossh.PublicKey) bool {
			return caPublicKey != nil && bytes.Equal(auth.Marshal(), caPublicKey.Marshal())
		},
	}

	// Use first listed principal for the check; fall back to the cert's key ID.
	principal := cert.KeyId
	if len(cert.ValidPrincipals) > 0 {
		principal = cert.ValidPrincipals[0]
	}

	return checker.CheckCert(principal, cert) == nil
}

// PublicKeyAuthHandler accepts only SSH certificates (any cert), not plain keys.
// Rejecting plain keys forces the SSH client to fall back to keyboard-interactive
// for viewers, or to present a certificate for admins.
func PublicKeyAuthHandler(_ ssh.Context, key ssh.PublicKey) bool {
	_, isCert := key.(*gossh.Certificate)
	return isCert
}

// KeyboardInteractiveAuthHandler accepts everyone without a challenge.
// This is the fallback for viewers who have no CA-signed certificate.
func KeyboardInteractiveAuthHandler(_ ssh.Context, _ gossh.KeyboardInteractiveChallenge) bool {
	return true
}
