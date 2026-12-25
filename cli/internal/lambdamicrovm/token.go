package lambdamicrovm

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// portSpec is one entry of allowedPorts.
type portSpec struct {
	Port  int `json:"port,omitempty"`
	Range *struct {
		Start int `json:"startPort"`
		End   int `json:"endPort"`
	} `json:"range,omitempty"`
	AllPorts *struct{} `json:"allPorts,omitempty"`
}

func (p portSpec) check() error {
	valid := func(n int) bool { return n >= 1 && n <= 65535 }
	set := 0
	if p.Port != 0 {
		set++
	}
	if p.Range != nil {
		set++
	}
	if p.AllPorts != nil {
		set++
	}
	if set != 1 || (p.Port != 0 && !valid(p.Port)) ||
		(p.Range != nil && (!valid(p.Range.Start) || !valid(p.Range.End) || p.Range.Start > p.Range.End)) {
		return invalid(`each allowedPorts entry is one of {"port":N}, {"range":{"startPort":N,"endPort":M}} or {"allPorts":{}}`)
	}
	return nil
}

func (p portSpec) allows(port int) bool {
	return p.AllPorts != nil || p.Port == port ||
		p.Range != nil && p.Range.Start <= port && port <= p.Range.End
}

type claims struct {
	ID      string     `json:"id"`
	Ports   []portSpec `json:"ports"`
	Expires int64      `json:"exp"`
}

// sealer makes endpoint tokens: compact JWE, direct key, AES-256-GCM. The key
// lives as long as the process, like the microVMs.
type sealer struct{ aead cipher.AEAD }

func newSealer() sealer {
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err) // the key length is fixed
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	return sealer{aead}
}

var (
	b64       = base64.RawURLEncoding
	jweHeader = b64.EncodeToString([]byte(`{"alg":"dir","enc":"A256GCM"}`))
)

func (s sealer) seal(c claims) (string, error) {
	plain, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, s.aead.NonceSize())
	_, _ = rand.Read(nonce)
	sealed := s.aead.Seal(nil, nonce, plain, []byte(jweHeader))
	tag := len(sealed) - s.aead.Overhead()
	return strings.Join([]string{jweHeader, "", b64.EncodeToString(nonce), b64.EncodeToString(sealed[:tag]), b64.EncodeToString(sealed[tag:])}, "."), nil
}

var errToken = errors.New("the token is missing, invalid or expired, or does not allow this port; create a new one with create-microvm-auth-token")

// open checks a token for one microVM and port.
func (s sealer) open(token, id string, port int, at time.Time) error {
	part := strings.Split(token, ".")
	if len(part) != 5 || part[0] != jweHeader || part[1] != "" {
		return errToken
	}
	nonce, err1 := b64.DecodeString(part[2])
	text, err2 := b64.DecodeString(part[3])
	tag, err3 := b64.DecodeString(part[4])
	if err1 != nil || err2 != nil || err3 != nil || len(nonce) != s.aead.NonceSize() {
		return errToken
	}
	plain, err := s.aead.Open(nil, nonce, append(text, tag...), []byte(jweHeader))
	var c claims
	if err != nil || json.Unmarshal(plain, &c) != nil || c.ID != id || at.Unix() >= c.Expires {
		return errToken
	}
	for _, p := range c.Ports {
		if p.allows(port) {
			return nil
		}
	}
	return errToken
}
