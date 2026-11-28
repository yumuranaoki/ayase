package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

type approvalSummary struct {
	names       []string
	more        bool
	unavailable bool
}

func fetchApprovals(ctx context.Context, ids []pullID) map[pullID]approvalSummary {
	var query strings.Builder
	query.WriteByte('{')
	for i, id := range ids {
		owner, repo, _ := strings.Cut(id.repository, "/")
		fmt.Fprintf(&query, `
			p%d: repository(owner: %q, name: %q) {
				pullRequest(number: %d) {
					latestOpinionatedReviews(first: 100) {
						pageInfo { hasNextPage }
						nodes { state author { login } }
					}
				}
			}`, i, owner, repo, id.number)
	}
	query.WriteByte('}')
	var result struct {
		Data map[string]struct {
			PullRequest *struct {
				LatestOpinionatedReviews *struct {
					PageInfo struct {
						HasNextPage bool `json:"hasNextPage"`
					} `json:"pageInfo"`
					Nodes []struct {
						State  string `json:"state"`
						Author *struct {
							Login string `json:"login"`
						} `json:"author"`
					} `json:"nodes"`
				} `json:"latestOpinionatedReviews"`
			} `json:"pullRequest"`
		} `json:"data"`
	}
	if err := ghJSON(ctx, &result, "api", "graphql", "--raw-field", "query="+query.String()); err != nil {
		result.Data = nil
	}
	summaries := make(map[pullID]approvalSummary, len(ids))
	for i, id := range ids {
		pr := result.Data[fmt.Sprintf("p%d", i)].PullRequest
		if pr == nil || pr.LatestOpinionatedReviews == nil {
			summaries[id] = approvalSummary{unavailable: true}
			continue
		}
		reviews := pr.LatestOpinionatedReviews
		summary := approvalSummary{more: reviews.PageInfo.HasNextPage}
		for _, review := range reviews.Nodes {
			if review.State != "APPROVED" || review.Author == nil || review.Author.Login == "" {
				continue
			}
			summary.names = append(summary.names, "@"+review.Author.Login)
		}
		sort.Strings(summary.names)
		summaries[id] = summary
	}
	return summaries
}

func (s approvalSummary) label() string {
	if s.unavailable {
		return "Approvals unavailable"
	}
	if len(s.names) == 0 {
		if s.more {
			return "Approvals: partial results"
		}
		return "Approved: -"
	}
	label := "Approved: " + strings.Join(s.names, ", ")
	if s.more {
		label += " (partial)"
	}
	return label
}
