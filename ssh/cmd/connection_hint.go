package cmd

import (
	"context"
	"errors"

	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/providers/ssh/pkg/ssh"
)

func logConnectionHint(err error) error {
	if connection, ok := errors.AsType[*ssh.ConnectionError](err); ok && !errors.Is(err, context.Canceled) {
		log.Errorw(
			"SSH connection failed ("+connection.Code+"): "+connection.Hint,
			"code", connection.Code,
			"hint", connection.Hint,
		)
	}
	return err
}
