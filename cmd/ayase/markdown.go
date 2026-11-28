package main

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func renderDescription(ctx context.Context, body string, width int) string {
	if strings.TrimSpace(body) == "" {
		return body
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "glow", "--style", "dark", "--width", strconv.Itoa(max(20, width)), "--pager=false", "--tui=false", "-")
	cmd.Stdin = strings.NewReader(body)
	output, err := cmd.Output()
	if err != nil {
		return body
	}
	rendered := strings.Trim(clean(string(output)), "\n")
	if strings.TrimSpace(rendered) == "" {
		return body
	}
	return rendered
}
