// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

//go:build ignore

package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func isHeaderLine(trimmed string) bool {
	return strings.HasPrefix(trimmed, "# Copyright ") ||
		strings.HasPrefix(trimmed, "# SPDX-License-Identifier:") ||
		strings.HasPrefix(trimmed, "// Copyright ") ||
		strings.HasPrefix(trimmed, "// SPDX-License-Identifier:")
}

func stripDocHeaders(content []byte) []byte {
	var out bytes.Buffer
	inFence := false
	justEntered := false
	strippedAny := false

	remaining := content
	for len(remaining) > 0 {
		var rawLine []byte
		idx := bytes.IndexByte(remaining, '\n')
		if idx == -1 {
			rawLine = remaining
			remaining = nil
		} else {
			rawLine = remaining[:idx+1]
			remaining = remaining[idx+1:]
		}

		trimmed := strings.TrimSpace(string(rawLine))

		if strings.HasPrefix(trimmed, "```") {
			if !inFence {
				inFence = true
				justEntered = true
				strippedAny = false
			} else {
				inFence = false
				justEntered = false
				strippedAny = false
			}
			out.Write(rawLine)
			continue
		}

		if inFence && justEntered {
			if isHeaderLine(trimmed) {
				strippedAny = true
				continue
			}
			if strippedAny && trimmed == "" {
				justEntered = false
				continue
			}
			justEntered = false
		}

		out.Write(rawLine)
	}

	return out.Bytes()
}

func main() {
	root := "docs"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}

		orig, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		updated := stripDocHeaders(orig)
		if !bytes.Equal(orig, updated) {
			if err := os.WriteFile(path, updated, 0o644); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "strip-doc-headers: %v\n", err)
		os.Exit(1)
	}
}
