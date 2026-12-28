package http

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type passwordCompromisedChecker interface {
	IsCompromised(context.Context, string) (bool, error)
}

type pwnedPasswordChecker struct {
	client   *http.Client
	endpoint string
}

func newPwnedPasswordChecker() passwordCompromisedChecker {
	return pwnedPasswordChecker{
		client:   &http.Client{Timeout: 3 * time.Second},
		endpoint: "https://api.pwnedpasswords.com/range/",
	}
}

func (c pwnedPasswordChecker) IsCompromised(ctx context.Context, password string) (bool, error) {
	hash := sha1.Sum([]byte(password))
	encoded := strings.ToUpper(hex.EncodeToString(hash[:]))
	prefix, suffix := encoded[:5], encoded[5:]

	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, c.endpoint+prefix, nil,
	)
	if err != nil {
		return false, fmt.Errorf("create compromised-password lookup: %w", err)
	}
	request.Header.Set("Add-Padding", "true")
	request.Header.Set("User-Agent", "ITHelpdesk-Go-PasswordPolicy")
	response, err := c.client.Do(request)
	if err != nil {
		return false, fmt.Errorf("request compromised-password range: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("compromised-password service returned HTTP %d", response.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20+1))
	if err != nil {
		return false, fmt.Errorf("read compromised-password range: %w", err)
	}
	if len(body) > 1<<20 {
		return false, fmt.Errorf("compromised-password response exceeds size limit")
	}
	for _, line := range strings.Split(string(body), "\n") {
		hashSuffix, count, found := strings.Cut(strings.TrimSpace(line), ":")
		if found && strings.EqualFold(hashSuffix, suffix) && count != "" && count != "0" {
			return true, nil
		}
	}
	return false, nil
}
