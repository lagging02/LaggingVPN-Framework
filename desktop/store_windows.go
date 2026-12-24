//go:build windows

package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dpapiMagicV1   = []byte("LVPN-DPAPI-V1\n")
	dpapiMagicV2   = []byte("LVPN-DPAPI-V2\n")
	dpapiEntropyV2 = []byte("LaggingVPN::DPAPI::Store::V2::2026")

	crypt32Sys           = windows.NewLazySystemDLL("crypt32.dll")
	procCryptProtectData = crypt32Sys.NewProc("CryptProtectData")
	procCryptUnprotect   = crypt32Sys.NewProc("CryptUnprotectData")
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

func dpapiProtect(plain, entropy []byte) ([]byte, error) {
	if len(plain) == 0 {
		return nil, nil
	}
	in := dataBlob{cbData: uint32(len(plain)), pbData: &plain[0]}
	var entPtr uintptr
	var entBlob dataBlob
	if len(entropy) > 0 {
		entBlob = dataBlob{cbData: uint32(len(entropy)), pbData: &entropy[0]}
		entPtr = uintptr(unsafe.Pointer(&entBlob))
	}
	var out dataBlob
	r, _, err := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0,
		entPtr,
		0, 0,
		0x01, // CRYPTPROTECT_UI_FORBIDDEN
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, fmt.Errorf("CryptProtectData failed: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.pbData)))
	res := make([]byte, out.cbData)
	copy(res, unsafe.Slice(out.pbData, out.cbData))
	return res, nil
}

func dpapiUnprotect(cipher, entropy []byte) ([]byte, error) {
	if len(cipher) == 0 {
		return nil, nil
	}
	in := dataBlob{cbData: uint32(len(cipher)), pbData: &cipher[0]}
	var entPtr uintptr
	var entBlob dataBlob
	if len(entropy) > 0 {
		entBlob = dataBlob{cbData: uint32(len(entropy)), pbData: &entropy[0]}
		entPtr = uintptr(unsafe.Pointer(&entBlob))
	}
	var out dataBlob
	r, _, err := procCryptUnprotect.Call(
		uintptr(unsafe.Pointer(&in)),
		0,
		entPtr,
		0, 0,
		0x01, // CRYPTPROTECT_UI_FORBIDDEN
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, fmt.Errorf("CryptUnprotectData failed: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.pbData)))
	res := make([]byte, out.cbData)
	copy(res, unsafe.Slice(out.pbData, out.cbData))
	return res, nil
}

func writeStoreFile(path string, plainJSON []byte) error {
	enc, err := dpapiProtect(plainJSON, dpapiEntropyV2)
	if err != nil {
		return err
	}
	encoded := make([]byte, len(dpapiMagicV2)+base64.StdEncoding.EncodedLen(len(enc)))
	copy(encoded, dpapiMagicV2)
	base64.StdEncoding.Encode(encoded[len(dpapiMagicV2):], enc)
	return writeStoreAtomic(path, encoded)
}

func readStoreFile(path string) (plain []byte, migrated bool, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	if bytes.HasPrefix(raw, dpapiMagicV2) {
		b64 := bytes.TrimSpace(raw[len(dpapiMagicV2):])
		cipher, decErr := base64.StdEncoding.DecodeString(string(b64))
		if decErr != nil {
			return nil, false, decErr
		}
		plain, err = dpapiUnprotect(cipher, dpapiEntropyV2)
		return plain, false, err
	}
	if bytes.HasPrefix(raw, dpapiMagicV1) {
		b64 := bytes.TrimSpace(raw[len(dpapiMagicV1):])
		cipher, decErr := base64.StdEncoding.DecodeString(string(b64))
		if decErr != nil {
			return nil, false, decErr
		}
		plain, err = dpapiUnprotect(cipher, nil)
		return plain, true, err
	}
	// Legacy plaintext JSON: return plaintext and flag for immediate DPAPI V2 migration.
	return raw, true, nil
}
