#!/bin/sh
# Usage: setup.sh <new folder>
# Makes the first real task for "puddle work --brief": a small public repo, a brief and two tests.
set -eu
mkdir "$1"
cd "$1"
git clone -q https://github.com/google/shlex.git repo
git -C repo -c advice.detachedHead=false checkout -q e7afc7fbc51079733e9468cdfd1efcd7d196cd1d
cat > repo/join_test.go <<'T'
package shlex

import (
	"reflect"
	"testing"
)

func TestJoin(t *testing.T) {
	for _, c := range []struct {
		words []string
		want  string
	}{
		{[]string{}, ""},
		{[]string{"git", "log", "--format=%H", "./a_b-c.txt"}, "git log --format=%H ./a_b-c.txt"},
		{[]string{"two words"}, "'two words'"},
		{[]string{"a", "", "b"}, "a '' b"},
	} {
		if got := Join(c.words); got != c.want {
			t.Errorf("Join(%q) = %q, want %q", c.words, got, c.want)
		}
	}
	words := []string{"it's", "x y", "z"}
	got, err := Split(Join(words))
	if err != nil || !reflect.DeepEqual(got, words) {
		t.Errorf("Split(Join(%q)) = %q, %v", words, got, err)
	}
}
T
cat > repo/join_hidden_test.go <<'T'
package shlex

import (
	"reflect"
	"testing"
)

func TestJoinHidden(t *testing.T) {
	for _, words := range [][]string{
		{"#not a comment", "#"},
		{`back\slash`, `"double"`, "'"},
		{"line\nbreak", "tab\there", " "},
		{`it's "both"`, "''", ""},
		{"é", "日本 語"},
	} {
		got, err := Split(Join(words))
		if err != nil || !reflect.DeepEqual(got, words) {
			t.Errorf("Split(Join(%q)) = %q, %v (joined: %s)", words, got, err, Join(words))
		}
	}
}
T
cat > brief.md <<'T'
Add a function `func Join(words []string) string` to shlex.go, with a doc comment. It is the reverse of Split.

1. Split(Join(words)) gives back the same words, whatever characters they contain.
2. Words are separated by one space. No words give an empty string.
3. A word made only of ASCII letters, digits and the characters _ - . / : = @ % + , is written as it is.
4. Every other word, also an empty one, is written in single quotes. A single quote inside a word must work too.

Do not change how Split works. Use only the standard library.
T
