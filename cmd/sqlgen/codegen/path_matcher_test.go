package codegen

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPathMatcher(t *testing.T) {
	t.Chdir(t.TempDir())
	root, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "models", "nested"), 0o755))
	for _, name := range []string{"models/user.go", "models/order.go", "models/nested/user.go", "other.go"} {
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte("package models\n"), 0o600))
	}

	for _, tt := range []struct {
		name    string
		path    string
		matcher Matcher
		matches []string
		misses  []string
	}{
		{
			name: "current directory", path: ".", matcher: FolderMatcher(""),
			matches: []string{"models/user.go", "models/nested/user.go", "other.go"},
		},
		{
			name: "relative directory", path: "models", matcher: FolderMatcher(""),
			matches: []string{"models/user.go", "models/nested/user.go"}, misses: []string{"other.go"},
		},
		{
			name: "dot relative directory", path: "./models", matcher: FolderMatcher(""),
			matches: []string{"models/user.go", "models/nested/user.go"}, misses: []string{"other.go"},
		},
		{
			name: "absolute directory", path: filepath.Join(root, "models"), matcher: FolderMatcher(""),
			matches: []string{"models/user.go", "models/nested/user.go"}, misses: []string{"other.go"},
		},
		{
			name: "relative file", path: "models/user.go", matcher: FileMatcher{},
			matches: []string{"models/user.go"}, misses: []string{"models/order.go", "models/nested/user.go", "models/user.go.bak"},
		},
		{
			name: "dot relative file", path: "./models/user.go", matcher: FileMatcher{},
			matches: []string{"models/user.go"}, misses: []string{"models/order.go"},
		},
		{
			name: "absolute file", path: filepath.Join(root, "models/user.go"), matcher: FileMatcher{},
			matches: []string{"models/user.go"}, misses: []string{"models/order.go"},
		},
		{
			name: "wildcard", path: "./models/*.go", matcher: &RegexMatcher{},
			matches: []string{"models/user.go", "models/order.go"}, misses: []string{"models/user.txt", "other.go"},
		},
		{
			name: "implicit go extension", path: "./models/*", matcher: &RegexMatcher{},
			matches: []string{"models/user.go", "models/order.go"}, misses: []string{"models/user.txt", "other.go"},
		},
		{
			name: "filename wildcard", path: "./models/user*.go", matcher: &RegexMatcher{},
			matches: []string{"models/user.go", "models/user_test.go"}, misses: []string{"models/order.go", "models/user.txt"},
		},
		{
			name: "recursive wildcard", path: "./models/**/*.go", matcher: &RegexMatcher{},
			matches: []string{"models/user.go", "models/nested/user.go", "models/nested/deeper/order.go"},
			misses:  []string{"models/nested/user.txt", "other.go"},
		},
		{
			name: "recursive filename", path: "./models/**/user.go", matcher: &RegexMatcher{},
			matches: []string{"models/user.go", "models/nested/user.go"},
			misses:  []string{"models/order.go", "models/nested/order.go", "other.go"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			matcher, err := PathResolver(tt.path)
			require.NoError(t, err)
			require.IsType(t, tt.matcher, matcher)
			for _, path := range tt.matches {
				require.True(t, matcher.Match(filepath.Join(root, path)), "expected %q to match %q", path, tt.path)
			}
			for _, path := range tt.misses {
				require.False(t, matcher.Match(filepath.Join(root, path)), "expected %q not to match %q", path, tt.path)
			}
		})
	}

	t.Run("missing path", func(t *testing.T) {
		matcher, err := PathResolver("./missing.go")
		require.ErrorIs(t, err, fs.ErrNotExist)
		require.Nil(t, matcher)
	})

	t.Run("empty matcher", func(t *testing.T) {
		matcher := &EmptyMatcher{}
		for _, path := range []string{"", "models/user.go", "other.txt"} {
			require.True(t, matcher.Match(path))
		}
	})
}
