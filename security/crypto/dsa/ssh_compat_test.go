package dsa_test

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"math/big"
	"reflect"
	"strings"
	"testing"

	"github.com/common-library/go/security/crypto/dsa"
	"golang.org/x/crypto/ssh"
)

// Public parameters and the signature of "sample" from RFC 6979 A.2.1,
// encoded as the legacy SSH public key and signature defined by RFC 4253 §6.6.
const legacyDSS = "AAAAB3NzaC1kc3MAAACBAIb1ygPc/rIlBj/4MKDHabndnWFTrZHXzif3h8QyeLRH5lM7hrGL7W6" +
	"KSLeEoUwlLFvg2/YLhtY4W9LxL7dj7Yhzq/0/W6LgqMClkILqwFaTXlKdr3xhBGeJnHet7fyEbI" +
	"gYcLexmytY+b4FIaFwAuO91rhmhe6Qs9mhsCt4Kxd5AAAAFQCZb5Z/bI44jZ4o0B4gX7qVelaYs" +
	"QAAAIAHsPklRhULYlFLt3HioMDOOH8DvabFa1BSCf8l/TwTPYm7zZfpBOCRFNmn3v3q38kHjqVE" +
	"0uQBruzEC7n7v3j9h5laEKHCfLd4m1lLp++1xDJqn+WaBw4TbbdxdUZK3KQXvl3OL0DRCkajo5Q" +
	"/Jqt/2cA5j/jHbuClaCaoqI8dvQAAAIBd9eAd7THQKX4nThaRwZL+WGj++eGahHdkVLEAzxb2U5" +
	"IZWji5BSPiVC7mGHHARAy4fDIvxLTS7F4efsdm4b6NTOk1Q33BHDyP1CYziTPr/nOcs0ZfTTZox" +
	"eRzUIJTseaC9ly9xPrpPC6iEjkOVJBahuIiMXC0Tqp9pd2f/Pt/Ow=="

func TestLegacySSHInterop(t *testing.T) {
	const line = "ssh-dss " + legacyDSS
	var key dsa.PublicKey
	if err := key.SetSsh("# comment\n" + `command="echo sample",no-pty ` + line + " example key\r\n"); err != nil {
		t.Fatal("could not read authorized key with options and a comment")
	}
	if got, err := key.GetSsh(); err != nil || got != line+"\n" {
		t.Fatal("authorized key did not retain the original public parameters")
	}
	pub, err := key.GetSshPublicKey()
	if err != nil || pub.Type() != "ssh-dss" || base64.StdEncoding.EncodeToString(pub.Marshal()) != legacyDSS {
		t.Fatal("unexpected SSH public key encoding")
	}
	material, ok := pub.(ssh.CryptoPublicKey)
	want := key.Get()
	if !ok || !reflect.DeepEqual(material.CryptoPublicKey(), &want) {
		t.Fatal("SSH key does not expose the original public parameters")
	}
	var restored dsa.PublicKey
	if err := restored.SetSshPublicKey(pub); err != nil || !reflect.DeepEqual(restored.Get(), want) {
		t.Fatal("could not import SSH public key into an empty receiver")
	}

	blob, err := hex.DecodeString("2E1A0C2562B2912CAAF89186FB0F42001585DA5529EFB6B0AFF2D7A68EB70CA313022253B9A88DF5")
	if err != nil {
		t.Fatal(err)
	}
	sig := &ssh.Signature{Format: "ssh-dss", Blob: blob}
	if err := pub.Verify([]byte("sample"), sig); err != nil {
		t.Fatal("reference signature rejected")
	}
	if pub.Verify([]byte("other"), sig) == nil {
		t.Fatal("signature accepted for a different message")
	}
	for _, bad := range []*ssh.Signature{
		nil,
		{Format: "ssh-dss", Blob: blob, Rest: []byte{1}},
		{Format: "ssh-ed25519", Blob: blob},
		{Format: "ssh-dss", Blob: blob[:len(blob)-1]},
	} {
		if pub.Verify([]byte("sample"), bad) == nil {
			t.Fatal("malformed signature accepted")
		}
	}
}

func TestLegacySSHImportPreservesReceiverOnError(t *testing.T) {
	const line = "ssh-dss " + legacyDSS + "\n"
	var key dsa.PublicKey
	if err := key.SetSsh(line); err != nil {
		t.Fatal("reference key rejected")
	}
	other, err := ssh.NewPublicKey(make(ed25519.PublicKey, ed25519.PublicKeySize))
	if err != nil {
		t.Fatal(err)
	}
	unchanged := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("invalid key accepted")
		}
		if got, err := key.GetSsh(); err != nil || got != line {
			t.Fatal("failed import modified the receiver")
		}
	}
	params := key.Get()
	invalid := ssh.Marshal(&struct {
		Type       string
		P, Q, G, Y *big.Int
	}{"ssh-dss", params.P, big.NewInt(0), params.G, params.Y})
	for name, input := range map[string]string{
		"unclosed quotes":    `command="invalid ` + line,
		"comment only":       "# " + line,
		"oversized payload":  "ssh-dss " + strings.Repeat("A", 1024),
		"invalid parameters": "ssh-dss " + base64.StdEncoding.EncodeToString(invalid),
		"malformed base64":   "ssh-dss !",
		"truncated payload":  "ssh-dss " + legacyDSS[:16],
		"wrong algorithm":    string(ssh.MarshalAuthorizedKey(other)),
		"wrong label":        "ssh-ed25519 " + legacyDSS,
	} {
		t.Run(name, func(t *testing.T) { unchanged(t, key.SetSsh(input)) })
	}
	unchanged(t, key.SetSshPublicKey(other))
	unchanged(t, key.SetSshPublicKey(nil))
	var typedNil *struct{ ssh.PublicKey }
	unchanged(t, key.SetSshPublicKey(typedNil))
}
