package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	releaseBranchPrefix = "release-please--branches--main--components--"
	requiredCheck       = "CI Success"
	statePending        = "pending"
)

type pullRequest struct {
	Number int    `json:"number"`
	User   author `json:"user"`
	Head   head   `json:"head"`
}

type author struct {
	Type string `json:"type"`
}

type head struct {
	Ref  string     `json:"ref"`
	SHA  string     `json:"sha"`
	Repo sourceRepo `json:"repo"`
}

type sourceRepo struct {
	FullName string `json:"full_name"`
}

type checkRun struct {
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion"`
	StartedAt  time.Time `json:"started_at"`
}

type api func(ctx context.Context, path string, into any) error

type waiter struct {
	repo           string
	get            api
	timeout, every time.Duration
}

func seconds(name string, fallback int) (time.Duration, error) {
	value := os.Getenv(name)
	if value == "" {
		return time.Duration(fallback) * time.Second, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return time.Duration(n) * time.Second, nil
}

func waitForReleasePR(ctx context.Context, out io.Writer) error {
	repo := os.Getenv("GH_REPO")
	if repo == "" {
		return errors.New("GH_REPO is not set")
	}
	timeout, err := seconds("WAIT_SECONDS", 3600)
	if err != nil {
		return err
	}
	every, err := seconds("POLL_SECONDS", 30)
	if err != nil {
		return err
	}
	return waiter{repo: repo, get: ghJSON, timeout: timeout, every: every}.run(ctx, out)
}

func (w waiter) candidates(ctx context.Context) ([]pullRequest, error) {
	var open []pullRequest
	path := "repos/" + w.repo + "/pulls?state=open&base=main&per_page=100"
	if err := w.get(ctx, path, &open); err != nil {
		return nil, err
	}
	open = slices.DeleteFunc(open, func(pr pullRequest) bool {
		return pr.Head.Repo.FullName != w.repo || pr.User.Type != "Bot" ||
			!strings.HasPrefix(pr.Head.Ref, releaseBranchPrefix) ||
			strings.HasSuffix(pr.Head.Ref, "--components--docker-sandbox")
	})
	slices.SortFunc(open, func(a, b pullRequest) int { return a.Number - b.Number })
	return open, nil
}

func (w waiter) state(ctx context.Context, sha string) (string, error) {
	var result struct {
		CheckRuns []checkRun `json:"check_runs"`
	}
	path := fmt.Sprintf("repos/%s/commits/%s/check-runs?check_name=%s&per_page=100",
		w.repo, sha, url.PathEscape(requiredCheck))
	if err := w.get(ctx, path, &result); err != nil {
		return "", err
	}
	if len(result.CheckRuns) == 0 {
		return statePending, nil
	}
	latest := slices.MaxFunc(result.CheckRuns, func(a, b checkRun) int {
		return a.StartedAt.Compare(b.StartedAt)
	})
	if latest.Status != "completed" {
		return statePending, nil
	}
	return latest.Conclusion, nil
}

type outcome struct {
	ready   *pullRequest
	failed  []string
	pending bool
}

func (w waiter) pass(ctx context.Context) (outcome, error) {
	var result outcome
	open, err := w.candidates(ctx)
	if err != nil {
		return result, err
	}
	for _, pr := range open {
		state, err := w.state(ctx, pr.Head.SHA)
		if err != nil {
			return result, err
		}
		switch state {
		case "success":
			result.ready = &pr
			return result, nil
		case statePending:
			result.pending = true
		default:
			result.failed = append(result.failed, fmt.Sprintf("#%d(%s)", pr.Number, state))
		}
	}
	return result, nil
}

func (w waiter) run(ctx context.Context, out io.Writer) error {
	deadline := time.Now().Add(w.timeout)
	for {
		result, err := w.pass(ctx)
		if err != nil {
			return err
		}
		if done, err := result.finish(out, !time.Now().Before(deadline)); done {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.every):
		}
	}
}

func (o outcome) finish(out io.Writer, late bool) (bool, error) {
	switch {
	case o.ready != nil:
		_, err := fmt.Fprintf(out, "number=%d\nsha=%s\n", o.ready.Number, o.ready.Head.SHA)
		return true, err
	case !o.pending && len(o.failed) == 0:
		fmt.Fprintln(os.Stderr, "no release pull request is open")
		return true, nil
	case o.pending && !late:
		return false, nil
	default:
		return true, fmt.Errorf("no release pull request passed CI (failed: %s); "+
			"re-run the failed CI jobs on the pull request, then re-run this job",
			strings.Join(o.failed, " "))
	}
}
