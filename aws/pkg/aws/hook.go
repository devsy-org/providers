package aws

import (
	"encoding/base64"
	"strings"

	"al.essio.dev/pkg/shellescape"
)

const (
	hookTmpPrefix = "/tmp/devsy-hook-"
	hookLogPrefix = "/var/log/devsy-hook-"
)

// isS3Reference returns true if the value is an S3 URI (case-sensitive s3:// prefix).
func isS3Reference(value string) bool {
	return strings.HasPrefix(value, "s3://")
}

// hookSnippet returns a shell snippet that executes a user-data hook.
// If value is empty, returns "". If value starts with s3://, generates a
// snippet that fetches the script from S3. Otherwise, base64-encodes the
// value and generates a snippet that decodes and executes it.
// All output is logged to /var/log/devsy-hook-<name>.log.
// Failures emit a warning to stderr but do not halt the script.
func hookSnippet(name string, value string) string {
	if value == "" {
		return ""
	}

	tmpFile := hookTmpPrefix + name + ".sh"
	logFile := hookLogPrefix + name + ".log"

	if isS3Reference(value) {
		return s3HookSnippet(name, value, tmpFile, logFile)
	}

	return inlineHookSnippet(name, value, tmpFile, logFile)
}

func inlineHookSnippet(name, commands, tmpFile, logFile string) string {
	return "\n\n" + renderScript(inlineHookScript,
		"@NAME@", name,
		"@ENCODED@", base64.StdEncoding.EncodeToString([]byte(commands)),
		"@TMP@", tmpFile,
		"@LOG@", logFile,
	)
}

func s3HookSnippet(name, s3URI, tmpFile, logFile string) string {
	return "\n\n" + renderScript(s3HookScript,
		"@NAME@", name,
		"@URI@", shellescape.Quote(s3URI),
		"@TMP@", tmpFile,
		"@LOG@", logFile,
	)
}
