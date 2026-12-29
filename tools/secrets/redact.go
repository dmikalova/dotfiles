package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/url"
	"sort"
	"strings"
)

const redacted = "[REDACTED]"

// A shorter value, such as a port, also matches text that is not a secret.
const minRedact = 8

// forms returns each spelling of the values that a command can print.
func forms(values []string) [][]byte {
	seen := map[string]bool{}
	add := func(s string) {
		if len(s) >= minRedact {
			seen[s] = true
		}
	}
	for _, value := range values {
		parts := []string{value}
		// A tool can print one line of a private key.
		parts = append(parts, strings.Split(value, "\n")...)
		if u, err := url.Parse(value); err == nil && u.User != nil {
			if password, ok := u.User.Password(); ok {
				parts = append(parts, password)
			}
		}
		for _, part := range parts {
			part = strings.TrimSpace(part)
			add(part)
			add(url.QueryEscape(part))
			add(url.PathEscape(part))
			add(base64.StdEncoding.EncodeToString([]byte(part)))
			if quoted, err := json.Marshal(part); err == nil {
				add(strings.Trim(string(quoted), `"`))
			}
		}
	}
	list := make([][]byte, 0, len(seen))
	for s := range seen {
		list = append(list, []byte(s))
	}
	// The longest first, so a URL goes before the password in it.
	sort.Slice(list, func(i, j int) bool { return len(list[i]) > len(list[j]) })
	return list
}

// redactor replaces each secret in a stream, also one that two writes split.
type redactor struct {
	out     io.Writer
	secrets [][]byte
	pending []byte
}

func (r *redactor) Write(p []byte) (int, error) {
	r.pending = append(r.pending, p...)
	return len(p), r.emit(false)
}

// Flush writes the text that was held back as the start of a secret.
func (r *redactor) Flush() error {
	return r.emit(true)
}

func (r *redactor) emit(final bool) error {
	var out []byte
	rest := r.pending
scan:
	for len(rest) > 0 {
		for _, secret := range r.secrets {
			if bytes.HasPrefix(rest, secret) {
				out = append(out, redacted...)
				rest = rest[len(secret):]
				continue scan
			}
			if !final && bytes.HasPrefix(secret, rest) {
				break scan
			}
		}
		out = append(out, rest[0])
		rest = rest[1:]
	}
	r.pending = append([]byte(nil), rest...)
	if len(out) == 0 {
		return nil
	}
	_, err := r.out.Write(out)
	return err
}
