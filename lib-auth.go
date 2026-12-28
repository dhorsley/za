//go:build !test

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	authDefaultIterations = 600000
	authSaltBytes         = 16
	authKeyBytes          = 32
	authTokenMaxBytes     = 4096
	authSealedFormat      = "za-sealed"
	authSealedVersion     = 1
	authSealedKDFAlg      = "pbkdf2-sha256"
	authSealedCipherAlg   = "aes-256-gcm"
	authSealedNonceBytes  = 12
	authSealedTagBytes    = 16
	authMaxPlaintextBytes = 16 << 20
	authEnvelopeOverhead  = 4096
	authMaxEnvelopeBytes  = ((authMaxPlaintextBytes + authSealedTagBytes + 2) / 3 * 4) + authEnvelopeOverhead
)

type authSealedKDF struct {
	Algorithm  string `json:"algorithm"`
	Iterations int    `json:"iterations"`
	Salt       string `json:"salt"`
}

type authSealedCipher struct {
	Algorithm  string `json:"algorithm"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

type authSealedEnvelope struct {
	Format  string           `json:"format"`
	Version int              `json:"version"`
	KDF     authSealedKDF    `json:"kdf"`
	Cipher  authSealedCipher `json:"cipher"`
}

func authSealedAAD(iterations int, saltB64 string) []byte {
	return []byte(fmt.Sprintf("%s|%d|%s|%d|%s|%s",
		authSealedFormat, authSealedVersion, authSealedKDFAlg, iterations, saltB64, authSealedCipherAlg))
}

func authSealText(plaintext, password string, iterations int) (string, error) {
	if password == "" {
		return "", errors.New("seal_text: password must not be empty")
	}
	if len(plaintext) > authMaxPlaintextBytes {
		return "", fmt.Errorf("seal_text: plaintext exceeds %d bytes", authMaxPlaintextBytes)
	}
	if iterations == 0 {
		iterations = authDefaultIterations
	}
	if iterations < 1 || iterations > 10000000 {
		return "", errors.New("seal_text: iterations must be between 1 and 10000000")
	}
	salt := make([]byte, authSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	nonce := make([]byte, authSealedNonceBytes)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, authKeyBytes)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	saltB64 := base64.StdEncoding.EncodeToString(salt)
	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), authSealedAAD(iterations, saltB64))
	env := authSealedEnvelope{
		Format:  authSealedFormat,
		Version: authSealedVersion,
		KDF: authSealedKDF{
			Algorithm:  authSealedKDFAlg,
			Iterations: iterations,
			Salt:       saltB64,
		},
		Cipher: authSealedCipher{
			Algorithm:  authSealedCipherAlg,
			Nonce:      base64.StdEncoding.EncodeToString(nonce),
			Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
		},
	}
	data, err := json.Marshal(env)
	if err != nil {
		return "", err
	}
	if len(data) > authMaxEnvelopeBytes {
		return "", fmt.Errorf("seal_text: sealed envelope exceeds %d bytes", authMaxEnvelopeBytes)
	}
	return string(data), nil
}

func authOpenText(envelope, password string) (string, error) {
	if password == "" {
		return "", errors.New("open_text: password must not be empty")
	}
	if len(envelope) > authMaxEnvelopeBytes {
		return "", fmt.Errorf("open_text: sealed data exceeds %d bytes", authMaxEnvelopeBytes)
	}
	var env authSealedEnvelope
	if err := json.Unmarshal([]byte(envelope), &env); err != nil {
		return "", errors.New("open_text: invalid sealed data")
	}
	if env.Format != authSealedFormat || env.Version != authSealedVersion {
		return "", errors.New("open_text: unsupported sealed data format or version")
	}
	if env.KDF.Algorithm != authSealedKDFAlg || env.Cipher.Algorithm != authSealedCipherAlg {
		return "", errors.New("open_text: unsupported sealed data algorithms")
	}
	if env.KDF.Iterations < 1 || env.KDF.Iterations > 10000000 {
		return "", errors.New("open_text: invalid iteration count")
	}
	salt, err := base64.StdEncoding.DecodeString(env.KDF.Salt)
	if err != nil || len(salt) != authSaltBytes {
		return "", errors.New("open_text: invalid salt")
	}
	nonce, err := base64.StdEncoding.DecodeString(env.Cipher.Nonce)
	if err != nil || len(nonce) != authSealedNonceBytes {
		return "", errors.New("open_text: invalid nonce")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(env.Cipher.Ciphertext)
	if err != nil || len(ciphertext) == 0 {
		return "", errors.New("open_text: invalid ciphertext")
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, env.KDF.Iterations, authKeyBytes)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, authSealedAAD(env.KDF.Iterations, env.KDF.Salt))
	if err != nil {
		return "", errors.New("open_text: incorrect password or corrupted sealed data")
	}
	if len(plain) > authMaxPlaintextBytes {
		return "", fmt.Errorf("open_text: plaintext exceeds %d bytes", authMaxPlaintextBytes)
	}
	return string(plain), nil
}

func authRandomToken(size int) (string, error) {
	if size <= 0 || size > authTokenMaxBytes {
		return "", fmt.Errorf("random_token: size must be between 1 and %d", authTokenMaxBytes)
	}
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func authPasswordHash(password string, iterations int) (string, error) {
	if password == "" {
		return "", errors.New("password_hash: password must not be empty")
	}
	if iterations == 0 {
		iterations = authDefaultIterations
	}
	if iterations < 1 || iterations > 10000000 {
		return "", errors.New("password_hash: iterations must be between 1 and 10000000")
	}

	salt := make([]byte, authSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, authKeyBytes)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s",
		iterations,
		base64.RawURLEncoding.EncodeToString(salt),
		base64.RawURLEncoding.EncodeToString(key),
	), nil
}

func authPasswordVerify(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false, errors.New("password_verify: unsupported hash format")
	}

	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 1 || iterations > 10000000 {
		return false, errors.New("password_verify: invalid iteration count")
	}

	salt, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false, errors.New("password_verify: invalid salt encoding")
	}

	want, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil {
		return false, errors.New("password_verify: invalid hash encoding")
	}

	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(want))
	if err != nil {
		return false, err
	}

	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

func authSecureCompare(a, b string) bool {
	ah := sha256.Sum256([]byte(a))
	bh := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(ah[:], bh[:]) == 1
}

func buildAuthLib() {
	features["auth"] = Feature{version: 1, category: "security"}
	categories["auth"] = []string{"random_token", "password_hash", "password_verify", "secure_compare", "seal_text", "open_text"}

	slhelp["random_token"] = LibHelp{in: "size", out: "string", action: "Returns a cryptographically secure URL-safe random token."}
	stdlib["random_token"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("random_token", args, 1, "1", "int"); !ok {
			return nil, err
		}
		return authRandomToken(args[0].(int))
	}

	slhelp["password_hash"] = LibHelp{in: "password[,iterations]", out: "string", action: "Returns a PBKDF2-HMAC-SHA256 password hash."}
	stdlib["password_hash"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("password_hash", args, 2,
			"2", "string", "int",
			"1", "string"); !ok {
			return nil, err
		}
		iterations := 0
		if len(args) == 2 {
			iterations = args[1].(int)
		}
		return authPasswordHash(args[0].(string), iterations)
	}

	slhelp["password_verify"] = LibHelp{in: "password,hash", out: "bool", action: "Verifies a password against a PBKDF2-HMAC-SHA256 hash."}
	stdlib["password_verify"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("password_verify", args, 1, "2", "string", "string"); !ok {
			return nil, err
		}
		return authPasswordVerify(args[0].(string), args[1].(string))
	}

	slhelp["secure_compare"] = LibHelp{in: "a,b", out: "bool", action: "Compares two strings in constant time."}
	stdlib["secure_compare"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("secure_compare", args, 1, "2", "string", "string"); !ok {
			return nil, err
		}
		return authSecureCompare(args[0].(string), args[1].(string)), nil
	}

	slhelp["seal_text"] = LibHelp{in: "plaintext,password[,iterations]", out: "string", action: fmt.Sprintf("Encrypts [#i1]plaintext[#i0] with a password using PBKDF2-HMAC-SHA256 and AES-256-GCM, returning a versioned JSON envelope. Default iterations: 600000. Limits: plaintext %d bytes; envelope %d bytes.", authMaxPlaintextBytes, authMaxEnvelopeBytes)}
	stdlib["seal_text"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("seal_text", args, 2, "3", "string", "string", "int", "2", "string", "string"); !ok {
			return nil, err
		}
		iterations := 0
		if len(args) == 3 {
			iterations = args[2].(int)
		}
		return authSealText(args[0].(string), args[1].(string), iterations)
	}

	slhelp["open_text"] = LibHelp{in: "envelope,password", out: "string", action: fmt.Sprintf("Decrypts a JSON envelope produced by seal_text using [#i1]password[#i0]. Fails on wrong password or tampered data. Limits: envelope %d bytes; plaintext %d bytes.", authMaxEnvelopeBytes, authMaxPlaintextBytes)}
	stdlib["open_text"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("open_text", args, 1, "2", "string", "string"); !ok {
			return nil, err
		}
		return authOpenText(args[0].(string), args[1].(string))
	}
}
