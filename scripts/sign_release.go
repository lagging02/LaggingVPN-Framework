package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type signedManifest struct {
	Version     string `json:"version"`
	DownloadURL string `json:"downloadUrl"`
	SHA256      string `json:"sha256"`
	Signature   string `json:"sig"`
}

func canonicalPayload(version, downloadURL, sha256Hex string) []byte {
	v := strings.TrimPrefix(strings.TrimSpace(version), "v")
	u := strings.TrimSpace(downloadURL)
	h := strings.ToLower(strings.TrimSpace(sha256Hex))
	return []byte("laggingvpn-release-v1\n" + v + "\n" + u + "\n" + h)
}

func readPrivateKey(path string) (ed25519.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}
	if len(b) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key length: got %d, want %d", len(b), ed25519.PrivateKeySize)
	}
	return ed25519.PrivateKey(b), nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: sign_release.go <keygen|pubkey|sign|verify> [flags]")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "keygen":
		fs := flag.NewFlagSet("keygen", flag.ExitOnError)
		outPath := fs.String("out", "", "Output private key file path")
		force := fs.Bool("force", false, "Overwrite existing key file")
		_ = fs.Parse(os.Args[2:])
		if strings.TrimSpace(*outPath) == "" {
			fmt.Fprintln(os.Stderr, "keygen requires -out")
			os.Exit(2)
		}
		if !*force {
			if _, err := os.Stat(*outPath); err == nil {
				fmt.Fprintf(os.Stderr, "refusing to overwrite existing key at %s (pass -force to override)\n", *outPath)
				os.Exit(1)
			}
		}
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "generate key: %v\n", err)
			os.Exit(1)
		}
		if err := os.MkdirAll(filepath.Dir(*outPath), 0o700); err != nil {
			fmt.Fprintf(os.Stderr, "create key dir: %v\n", err)
			os.Exit(1)
		}
		privB64 := base64.StdEncoding.EncodeToString(priv) + "\n"
		if err := os.WriteFile(*outPath, []byte(privB64), 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "write key: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(base64.StdEncoding.EncodeToString(pub))

	case "pubkey":
		fs := flag.NewFlagSet("pubkey", flag.ExitOnError)
		keyPath := fs.String("key", "", "Private key file path")
		_ = fs.Parse(os.Args[2:])
		priv, err := readPrivateKey(*keyPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read key: %v\n", err)
			os.Exit(1)
		}
		pub := priv.Public().(ed25519.PublicKey)
		fmt.Println(base64.StdEncoding.EncodeToString(pub))

	case "sign":
		fs := flag.NewFlagSet("sign", flag.ExitOnError)
		keyPath := fs.String("key", "", "Private key file path")
		version := fs.String("version", "", "Release version")
		downloadURL := fs.String("url", "", "Installer download URL")
		shaHex := fs.String("sha256", "", "Installer SHA-256 hex")
		_ = fs.Parse(os.Args[2:])
		if *keyPath == "" || *version == "" || *downloadURL == "" || *shaHex == "" {
			fmt.Fprintln(os.Stderr, "sign requires -key, -version, -url, and -sha256")
			os.Exit(2)
		}
		priv, err := readPrivateKey(*keyPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read key: %v\n", err)
			os.Exit(1)
		}
		sig := ed25519.Sign(priv, canonicalPayload(*version, *downloadURL, *shaHex))
		fmt.Println(base64.StdEncoding.EncodeToString(sig))

	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		pubB64 := fs.String("pub", "", "Base64 Ed25519 public key")
		manifestPath := fs.String("manifest", "", "Path to latest.json")
		_ = fs.Parse(os.Args[2:])
		if *pubB64 == "" || *manifestPath == "" {
			fmt.Fprintln(os.Stderr, "verify requires -pub and -manifest")
			os.Exit(2)
		}
		pub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(*pubB64))
		if err != nil || len(pub) != ed25519.PublicKeySize {
			fmt.Fprintln(os.Stderr, "invalid Ed25519 public key")
			os.Exit(1)
		}
		raw, err := os.ReadFile(*manifestPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read manifest: %v\n", err)
			os.Exit(1)
		}
		var m signedManifest
		if err := json.Unmarshal(raw, &m); err != nil {
			fmt.Fprintf(os.Stderr, "parse manifest: %v\n", err)
			os.Exit(1)
		}
		sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(m.Signature))
		if err != nil || len(sig) != ed25519.SignatureSize {
			fmt.Fprintln(os.Stderr, "invalid or missing manifest signature")
			os.Exit(1)
		}
		if !ed25519.Verify(ed25519.PublicKey(pub), canonicalPayload(m.Version, m.DownloadURL, m.SHA256), sig) {
			fmt.Fprintln(os.Stderr, "signature verification failed")
			os.Exit(1)
		}
		fmt.Println("Manifest signature OK")

	default:
		fmt.Fprintf(os.Stderr, "Unknown subcommand: %s\n", os.Args[1])
		os.Exit(2)
	}
}
