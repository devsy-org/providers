package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
)

const usage = `usage: ci <command>
  new <name> [--machine]      start a provider from the template
  check-index                 verify every provider is listed and tested
  changed [base]              print the providers affected since base, as JSON
  releases                    split release-please outputs from $OUTPUTS
  wait-release-pr             wait for a release pull request that passed CI
  publish <provider> <version>  build a provider and publish its release`

func main() {
	if err := start(); err != nil {
		fmt.Fprintf(os.Stderr, "::error::%v\n", err)
		os.Exit(1)
	}
}

func start() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return run(ctx, os.Args[1:], os.Stdout)
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	repo, err := openRepo(".")
	if err != nil {
		return err
	}
	commands := map[string]func(args []string) error{
		"check-index": func([]string) error {
			return repo.checkIndex()
		},
		"new": func(args []string) error {
			return repo.create(ctx, args, out)
		},
		"changed": func(args []string) error {
			return repo.printChanged(ctx, append(args, "")[0], out)
		},
		"releases": func([]string) error {
			return splitReleases(os.Getenv("OUTPUTS"), out)
		},
		"wait-release-pr": func([]string) error {
			return waitForReleasePR(ctx, out)
		},
		"publish": func(args []string) error {
			return repo.publish(ctx, args[0], args[1], out)
		},
	}
	arguments := map[string][]int{
		"check-index": {
			0,
		},
		"changed":         {0, 1},
		"new":             {1, 2},
		"releases":        {0},
		"wait-release-pr": {0},
		"publish":         {2},
	}
	if !slices.Contains(arguments[args[0]], len(args)-1) {
		return errors.New(usage)
	}
	return commands[args[0]](args[1:])
}
