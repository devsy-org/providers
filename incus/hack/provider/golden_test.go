package main

import (
	"testing"

	"github.com/devsy-org/providers/lib/spec/spectest"
)

func TestProviderYAML(t *testing.T) {
	spectest.Golden(t, providerName, define)
}
