package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/crypto/ssh"
)

const (
	sshModeManual  = "manual"
	sshModeManaged = "managed"

	publicKeyMarker          = "{{HARVESTER_SSH_PUBLIC_KEY}}"
	keyFingerprintAnnotation = "devsy.sh/ssh-key-fingerprint"
)

var fingerprintPattern = regexp.MustCompile(`^SHA256:[A-Za-z0-9+/]{43}$`)

type managedKey struct{ Path, PublicKey, Fingerprint string }

func validateSSH(c config) error {
	switch c.SSHMode {
	case "", sshModeManual:
	case sshModeManaged:
		if c.SSHPublicKey != "" || c.SSHKeyPath != "" {
			return errors.New("HARVESTER_SSH_MODE=managed generates its own key; unset HARVESTER_SSH_PUBLIC_KEY and HARVESTER_SSH_KEY_PATH")
		}
	default:
		return errors.New("HARVESTER_SSH_MODE must be manual or managed")
	}
	_, err := splitFlags(c.SSHFlags)
	return err
}

func splitFlags(flags string) ([]string, error) {
	var args []string
	var current strings.Builder
	var quote rune
	started := false
	for _, r := range flags {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			current.WriteRune(r)
		case r == '"' || r == '\'' && (current.Len() == 0 || strings.HasSuffix(current.String(), "=")):
			quote, started = r, true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(r)
			started = true
		}
	}
	if quote != 0 {
		return nil, errors.New("HARVESTER_SSH_FLAGS has an unterminated quote")
	}
	if started {
		args = append(args, current.String())
	}
	return args, nil
}

func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, `~\`) {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("expand %s: %w", path, err)
	}
	return filepath.Join(home, path[1:]), nil
}

func managedKeyDir(c config) (string, error) {
	if len(c.Namespace) > 63 || !kubernetesName.MatchString(c.Namespace) || len(c.VMName) > 253 || !kubernetesName.MatchString(c.VMName) {
		return "", errors.New("managed SSH keys require a valid Harvester namespace and VM name")
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate managed SSH key directory: %w", err)
	}
	return filepath.Join(base, "devsy-harvester", "keys", c.Namespace, c.VMName), nil
}

func managedKeyPath(c config, fingerprint string) (string, error) {
	if !fingerprintPattern.MatchString(fingerprint) {
		return "", errors.New("VM has an invalid managed SSH key fingerprint")
	}
	dir, err := managedKeyDir(c)
	if err != nil {
		return "", err
	}
	name := strings.NewReplacer("/", "_", "+", "-").Replace(strings.TrimPrefix(fingerprint, "SHA256:"))
	return filepath.Join(dir, name), nil
}

func newManagedKey(c config) (managedKey, error) {
	dir, err := managedKeyDir(c)
	if err != nil {
		return managedKey{}, err
	}
	data, err := newPrivateKey()
	if err != nil {
		return managedKey{}, err
	}
	signer, err := ssh.ParsePrivateKey(data)
	if err != nil {
		return managedKey{}, fmt.Errorf("parse SSH key: %w", err)
	}
	key := managedKey{
		PublicKey:   strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))),
		Fingerprint: ssh.FingerprintSHA256(signer.PublicKey()),
	}
	key.Path, err = managedKeyPath(c, key.Fingerprint)
	if err != nil {
		return managedKey{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return managedKey{}, fmt.Errorf("create managed SSH key directory: %w", err)
	}
	if err := writeNewFile(key.Path, data); err != nil {
		return managedKey{}, fmt.Errorf("save managed SSH key: %w", err)
	}
	return key, nil
}

func newPrivateKey() ([]byte, error) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate SSH key: %w", err)
	}
	block, err := ssh.MarshalPrivateKey(private, "devsy-harvester")
	if err != nil {
		return nil, fmt.Errorf("encode SSH key: %w", err)
	}
	return pem.EncodeToMemory(block), nil
}

func temporaryPublicKey() (string, error) {
	data, err := newPrivateKey()
	if err != nil {
		return "", err
	}
	signer, err := ssh.ParsePrivateKey(data)
	if err != nil {
		return "", fmt.Errorf("parse SSH key: %w", err)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))), nil
}

func writeNewFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	return errors.Join(writeErr, file.Close())
}

func removeManagedKey(c config, fingerprint string) error {
	if fingerprint == "" {
		return nil
	}
	path, err := managedKeyPath(c, fingerprint)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	_ = os.Remove(filepath.Dir(path))
	return nil
}

func vmKeyPath(c config, fingerprint string) (string, error) {
	if fingerprint == "" {
		if c.SSHKeyPath == "" {
			return "", nil
		}
		return expandHome(c.SSHKeyPath)
	}
	path, err := managedKeyPath(c, fingerprint)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("this VM was created with a managed SSH key that is not on this computer; connect from the computer that created it")
	} else if err != nil {
		return "", fmt.Errorf("read managed SSH key: %w", err)
	}
	return path, nil
}
