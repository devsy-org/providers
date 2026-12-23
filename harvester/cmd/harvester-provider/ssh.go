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
	"strings"

	"golang.org/x/crypto/ssh"
)

const (
	sshModeManual  = "manual"
	sshModeManaged = "managed"

	publicKeyMarker          = "{{HARVESTER_SSH_PUBLIC_KEY}}"
	keyFingerprintAnnotation = "devsy.sh/ssh-key-fingerprint"
	privateKeyFile           = "id_ed25519"
)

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
		case (r == '"' || r == '\'') && (current.Len() == 0 || strings.HasSuffix(current.String(), "=")):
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

func loadManagedKey(c config) (managedKey, error) {
	dir, err := managedKeyDir(c)
	if err != nil {
		return managedKey{}, err
	}
	path := filepath.Join(dir, privateKeyFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return managedKey{}, fmt.Errorf("read managed SSH key: %w", err)
	}
	signer, err := ssh.ParsePrivateKey(data)
	if err != nil {
		return managedKey{}, fmt.Errorf("parse managed SSH key %s: %w", path, err)
	}
	return managedKey{
		Path:        path,
		PublicKey:   strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))),
		Fingerprint: ssh.FingerprintSHA256(signer.PublicKey()),
	}, nil
}

func ensureManagedKey(c config) (managedKey, error) {
	key, err := loadManagedKey(c)
	if !errors.Is(err, fs.ErrNotExist) {
		return key, err
	}
	dir, err := managedKeyDir(c)
	if err != nil {
		return managedKey{}, err
	}
	data, err := newPrivateKey()
	if err != nil {
		return managedKey{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return managedKey{}, fmt.Errorf("create managed SSH key directory: %w", err)
	}
	if err := writeNewFile(filepath.Join(dir, privateKeyFile), data); err != nil {
		return managedKey{}, fmt.Errorf("save managed SSH key: %w", err)
	}
	return loadManagedKey(c)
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

func writeNewFile(path string, data []byte) (err error) {
	temp, err := os.CreateTemp(filepath.Dir(path), ".new-*")
	if err != nil {
		return err
	}
	defer func() {
		if removeErr := os.Remove(temp.Name()); err == nil && removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			err = removeErr
		}
	}()
	_, writeErr := temp.Write(data)
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

func removeManagedKey(c config, vmFingerprint string, vmExisted bool) error {
	if vmExisted && vmFingerprint == "" || !vmExisted && c.SSHMode != sshModeManaged {
		return nil
	}
	key, err := loadManagedKey(c)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if vmExisted && key.Fingerprint != vmFingerprint {
		return nil
	}
	return os.RemoveAll(filepath.Dir(key.Path))
}

func vmKeyPath(c config, fingerprint string) (string, error) {
	if fingerprint == "" {
		if c.SSHKeyPath == "" {
			return "", nil
		}
		return expandHome(c.SSHKeyPath)
	}
	key, err := loadManagedKey(c)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("this VM was created with a managed SSH key that is not on this computer; connect from the computer that created it")
	}
	if err != nil {
		return "", err
	}
	if key.Fingerprint != fingerprint {
		return "", errors.New("the local managed SSH key does not belong to this VM; refusing to use it")
	}
	return key.Path, nil
}
