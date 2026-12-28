package dsa

import (
	"bytes"
	"crypto"
	//lint:ignore SA1019 Only for existing SSH public keys.
	"crypto/dsa"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"math/big"
	"reflect"
	"strings"

	"golang.org/x/crypto/ssh"
)

// RFC 4253 §6.6. x/crypto/ssh no longer parses ssh-dss.
const sshDSA = "ssh-dss"

// Length-prefixed name and four mpints, each with at most one sign byte.
const maxSSHBlob = 4 + len(sshDSA) + 4*4 + 3*129 + 21

var errSSHKey = errors.New("dsa: invalid ssh-dss public key")

type sshDSAWire struct {
	Name       string
	P, Q, G, Y *big.Int
}

type sshDSAKey struct{ key *dsa.PublicKey }

var _ ssh.CryptoPublicKey = sshDSAKey{}

func (k sshDSAKey) Type() string { return sshDSA }

func (k sshDSAKey) Marshal() []byte {
	return ssh.Marshal(&sshDSAWire{sshDSA, k.key.P, k.key.Q, k.key.G, k.key.Y})
}

func cloneKey(key *dsa.PublicKey) *dsa.PublicKey {
	return &dsa.PublicKey{
		Parameters: dsa.Parameters{
			P: new(big.Int).Set(key.P),
			Q: new(big.Int).Set(key.Q),
			G: new(big.Int).Set(key.G),
		},
		Y: new(big.Int).Set(key.Y),
	}
}

func (k sshDSAKey) CryptoPublicKey() crypto.PublicKey { return cloneKey(k.key) }

// Verify checks existing RFC 4253 signatures, which use SHA-1 and two
// fixed-width 20-byte integers. Honor runtimes that disable SHA-1.
func (k sshDSAKey) Verify(data []byte, sig *ssh.Signature) error {
	if sig == nil || sig.Format != sshDSA || len(sig.Blob) != 40 || len(sig.Rest) != 0 {
		return errors.New("dsa: invalid SSH signature encoding")
	}
	h := sha1.New()
	if _, err := h.Write(data); err != nil {
		return err
	}
	r := new(big.Int).SetBytes(sig.Blob[:20])
	s := new(big.Int).SetBytes(sig.Blob[20:])
	if !dsa.Verify(k.key, h.Sum(nil), r, s) {
		return errors.New("dsa: SSH signature verification failed")
	}
	return nil
}

func isSSHDSA(key ssh.PublicKey) bool {
	v := reflect.ValueOf(key)
	return key != nil && !(v.Kind() == reflect.Pointer && v.IsNil()) && key.Type() == sshDSA
}

func validSSHKey(key *dsa.PublicKey) bool {
	if key.P == nil || key.Q == nil || key.G == nil || key.Y == nil ||
		key.P.Sign() <= 0 || key.P.BitLen() != 1024 || key.Q.Sign() <= 0 || key.Q.BitLen() != 160 {
		return false
	}
	one := big.NewInt(1)
	for _, v := range []*big.Int{key.G, key.Y} {
		if v.Cmp(one) <= 0 || v.Cmp(key.P) >= 0 || new(big.Int).Exp(v, key.Q, key.P).Cmp(one) != 0 {
			return false
		}
	}
	return key.P.ProbablyPrime(32) && key.Q.ProbablyPrime(32)
}

func (pub *PublicKey) setSSHBlob(blob []byte) error {
	var w sshDSAWire
	if pub == nil || len(blob) > maxSSHBlob || ssh.Unmarshal(blob, &w) != nil || w.Name != sshDSA {
		return errSSHKey
	}
	key := dsa.PublicKey{Parameters: dsa.Parameters{P: w.P, Q: w.Q, G: w.G}, Y: w.Y}
	if !validSSHKey(&key) || !bytes.Equal(ssh.Marshal(&w), blob) {
		return errSSHKey
	}
	pub.publicKey = key
	return nil
}

// Read only the public key. The optional first field can contain quoted
// spaces and escaped quotes. Never look for a key inside an option or comment.
func authorizedDSAKey(text string) ([]byte, error) {
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.Trim(strings.TrimSuffix(line, "\r"), " \t")
		if line == "" || line[0] == '#' {
			continue
		}
		if strings.ContainsAny(line, "\r\x00") {
			return nil, errSSHKey
		}
		quoted := false
		for i, b := range line {
			if b == '"' && (i == 0 || line[i-1] != '\\') {
				quoted = !quoted
			}
			if (b == ' ' || b == '\t') && !quoted {
				if line[:i] != sshDSA {
					line = strings.TrimLeft(line[i:], " \t")
				}
				break
			}
		}
		i := strings.IndexAny(line, " \t")
		if quoted || i < 0 || line[:i] != sshDSA {
			return nil, errSSHKey
		}
		encoded := strings.TrimLeft(line[i:], " \t")
		if end := strings.IndexAny(encoded, " \t"); end >= 0 {
			encoded = encoded[:end]
		}
		if len(encoded) > base64.StdEncoding.EncodedLen(maxSSHBlob) {
			return nil, errSSHKey
		}
		return base64.StdEncoding.Strict().DecodeString(encoded)
	}
	return nil, errSSHKey
}
