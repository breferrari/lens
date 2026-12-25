// Package release says which releases of Lens are real. Each has a list of checksums, signed with a key whose public
// half is built into Lens.
package release

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	_ "embed" // for the public keys
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Sums and Signature are the names of the two files that a release has beside its builds.
const (
	Sums      = "SHA256SUMS"
	Signature = "SHA256SUMS.sig"
)

//go:embed keys.txt
var builtIn string

// Key is a public key, and the GitHub environment that holds the private half.
type Key struct {
	Name   string
	Public ed25519.PublicKey
}

// Keys gives the public keys that are built into this Lens.
func Keys() ([]Key, error) { return ReadKeys(builtIn) }

// ReadKeys reads a line for each key: its name, a space, and the key in base64.
func ReadKeys(text string) (keys []Key, err error) {
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		name, key, _ := strings.Cut(line, " ")
		b, err := base64.StdEncoding.DecodeString(key)
		if err != nil || len(b) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("the public key %q cannot be read", name)
		}
		keys = append(keys, Key{name, b})
	}
	return keys, nil
}

// WriteKeys is the opposite of ReadKeys.
func WriteKeys(keys []Key) string {
	var s strings.Builder
	for _, k := range keys {
		s.WriteString(k.Name + " " + base64.StdEncoding.EncodeToString(k.Public) + "\n")
	}
	return s.String()
}

var number = regexp.MustCompile(`^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`)

// IsVersion says whether a release may have this name: v1.2.3, and nothing after it.
func IsVersion(s string) bool { return number.MatchString(s) }

// Next is the version after the newest one of the tags. A bump is patch, minor or major. Without a release it is v0.1.0.
func Next(tags []string, bump string) (string, error) {
	at := slices.Index([]string{"major", "minor", "patch"}, bump)
	if at < 0 {
		return "", fmt.Errorf("%q is none of patch, minor and major", bump)
	}
	var newest []int
	for _, t := range tags {
		if !IsVersion(t) {
			continue
		}
		v := make([]int, 3)
		for i, n := range number.FindStringSubmatch(t)[1:] {
			var err error
			if v[i], err = strconv.Atoi(n); err != nil {
				return "", fmt.Errorf("read the tag %s: %w", t, err)
			}
		}
		if slices.Compare(v, newest) > 0 {
			newest = v
		}
	}
	if newest == nil {
		return "v0.1.0", nil
	}
	newest[at]++
	clear(newest[at+1:])
	return fmt.Sprintf("v%d.%d.%d", newest[0], newest[1], newest[2]), nil
}

// message is what is signed. It names the version, so that an old release cannot be passed off as a new one.
func message(version string, sums []byte) []byte {
	return append([]byte("lens "+version+"\n"), sums...)
}

// NewKey makes a pair of keys. The private half is text, as Sign wants it.
func NewKey() (private string, public ed25519.PublicKey, err error) {
	public, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", nil, err
	}
	return base64.StdEncoding.EncodeToString(key.Seed()), public, nil
}

// Sign signs the checksums of a version. An error never holds any part of the key.
func Sign(private, version string, sums []byte) (signature []byte, err error) {
	if !IsVersion(version) {
		return nil, fmt.Errorf("%q is not a version like v1.2.3", version)
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(private))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("the private key cannot be read")
	}
	s := ed25519.Sign(ed25519.NewKeyFromSeed(seed), message(version, sums))
	return []byte(base64.StdEncoding.EncodeToString(s) + "\n"), nil
}

// Verify fails unless one of the keys signed exactly these checksums for exactly this version.
func Verify(keys []Key, version string, sums, signature []byte) error {
	if !IsVersion(version) {
		return fmt.Errorf("%q is not a version like v1.2.3", version)
	}
	s, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signature)))
	if err != nil || len(s) != ed25519.SignatureSize {
		return errors.New("the signature cannot be read")
	}
	for _, k := range keys {
		if ed25519.Verify(k.Public, message(version, sums), s) {
			return nil
		}
	}
	return errors.New("no key that Lens trusts signed this")
}

// Sum is the line of the list for a file, as shasum writes it.
func Sum(name string, content []byte) string {
	return fmt.Sprintf("%x  %s\n", sha256.Sum256(content), name)
}
