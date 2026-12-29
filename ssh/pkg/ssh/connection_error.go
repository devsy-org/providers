package ssh

import (
	"context"
	"strings"
)

const (
	CodeUnreachable = "ssh_unreachable"
	CodeAuthFailed  = "ssh_auth_failed"
)

type ConnectionError struct {
	Code  string
	Hint  string
	cause error
}

func (err *ConnectionError) Error() string { return err.cause.Error() }

func (err *ConnectionError) Unwrap() error { return err.cause }

func classifyConnection(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return err
	}
	if isAuthFailure(err.Error()) {
		return &ConnectionError{
			Code: CodeAuthFailed,
			Hint: "Check the SSH user and that the host accepts the key in your SSH config's " +
				"first IdentityFile; the built-in client does not use ssh-agent or other keys.",
			cause: err,
		}
	}
	return &ConnectionError{
		Code: CodeUnreachable,
		Hint: "Check the host name and port, and that the SSH server is running and reachable; " +
			"the built-in client does not use ProxyJump or ProxyCommand.",
		cause: err,
	}
}

func isAuthFailure(message string) bool {
	return strings.Contains(message, "ssh: unable to authenticate") ||
		strings.Contains(message, "too many authentication failures")
}
