package state

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/c360studio/ateam/internal/review"
)

// ReviewRounds is what a PR's comments say about its reviews: the newest review record, the REQUEST CHANGES records,
// oldest first, and the count the newest review-rounds-continue: line names (#411).
type ReviewRounds struct {
	Review     *review.RecordComment
	Rejections []ReviewRound
	Continue   int
}

// ReviewRound is one REQUEST CHANGES record, with its comment's link.
type ReviewRound struct {
	review.RecordComment
	URL string
}

// ReadReviewRounds reads a PR's review rounds from the PR itself, never the sync cache, which can hold another
// repository's PR of that number (#819). cfg is the forge review.ReadPullBody read the same PR from, so both reads
// reach one repository: on GitHub gh resolves {owner}/{repo} for both. A read that could have missed a comment is an
// error, because a missing one could be a REQUEST CHANGES record.
func ReadReviewRounds(ctx context.Context, cfg review.ForgeConfig, pr int, policy review.Policy) (ReviewRounds, error) {
	read := giteaPRComments
	if cfg.Provider == string(ForgeGitHub) {
		read = ghPRComments
	}
	comments, err := read(ctx, cfg, pr)
	if err != nil {
		return ReviewRounds{}, fmt.Errorf("read the comments of pull request #%d: %w", pr, err)
	}
	var r ReviewRounds
	if rec, _ := latestReview(comments); rec != nil {
		canon := policy.Canonical(*rec)
		r.Review = &canon
	}
	r.Rejections, r.Continue = reviewRounds(comments)
	for i := range r.Rejections {
		r.Rejections[i].RecordComment = policy.Canonical(r.Rejections[i].RecordComment)
	}
	return r, nil
}

func ghPRComments(ctx context.Context, _ review.ForgeConfig, pr int) ([]forgeComment, error) {
	cmd := ghCommand(ctx, "", "api", "--paginate", fmt.Sprintf("repos/{owner}/{repo}/issues/%d/comments?per_page=100", pr))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("gh: %s", strings.TrimSpace(stderr.String()))
		}
		return nil, err
	}
	return parseComments(out, true) // gh prints the pages as one list or as lists one after the other
}

// parseComments returns the comments a forge's answer holds: one JSON list, or with pages any number of them. Anything
// else in the answer is an error, an entry with no body included: read as a comment that says nothing, it could hide a
// REQUEST CHANGES record.
func parseComments(answer []byte, pages bool) ([]forgeComment, error) {
	malformed := errors.New("the forge answered something other than a list of comments")
	var all []forgeComment
	dec := json.NewDecoder(bytes.NewReader(answer))
	for lists := 0; ; lists++ {
		var list []*struct {
			forgeComment
			Body *string `json:"body"`
		}
		err := dec.Decode(&list)
		if errors.Is(err, io.EOF) && lists > 0 {
			return all, nil
		}
		if err != nil || list == nil || (lists > 0 && !pages) {
			return nil, malformed
		}
		for _, entry := range list {
			if entry == nil || entry.Body == nil {
				return nil, malformed
			}
			c := entry.forgeComment
			c.Body = *entry.Body
			all = append(all, c)
		}
	}
}

// giteaPRComments reads the one response Gitea answers with (it ignores page and limit there) and refuses one
// whose X-Total-Count, when it has one, is anything but the number of comments it holds.
func giteaPRComments(ctx context.Context, cfg review.ForgeConfig, pr int) ([]forgeComment, error) {
	target, err := giteaTarget(ForgeConfig{Provider: ForgeGitea, BaseURL: cfg.BaseURL, Owner: cfg.Owner, Repo: cfg.Repo})
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("%s/api/v1/repos/%s/%s/issues/%d/comments", target.BaseURL, target.Owner, target.Repo, pr)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if cfg.Token != "" {
		req.Header.Set("Authorization", "token "+cfg.Token)
	}
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gitea answered HTTP %d", resp.StatusCode)
	}
	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	comments, err := parseComments(answer, false)
	if err != nil {
		return nil, err
	}
	for _, total := range resp.Header.Values("X-Total-Count") {
		if n, err := strconv.Atoi(total); err != nil || n != len(comments) {
			return nil, fmt.Errorf("gitea sent %d comments and the total %q", len(comments), total)
		}
	}
	return comments, nil
}
