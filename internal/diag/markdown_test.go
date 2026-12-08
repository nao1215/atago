package diag

import "testing"

// TestAnchor_FollowsGitHubHeadingIDs: a link into doc/errors.md has to land
// on the heading GitHub renders, which lowercases the text, keeps letters,
// digits, '-' and '_', turns spaces into '-', and drops other punctuation.
// Dropping '_' broke the link to a heading that names sandbox_home.
func TestAnchor_FollowsGitHubHeadingIDs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		summary, want string
	}{
		{"a key is not allowed here", "atg2105--a-key-is-not-allowed-here"},
		{"an env gives a sandbox_home child a bus", "atg2105--an-env-gives-a-sandbox_home-child-a-bus"},
		{"`equals` (bytes), not CRLF!", "atg2105--equals-bytes-not-crlf"},
	}
	for _, c := range cases {
		if got := anchor(Entry{Code: 2105, Summary: c.summary}); got != c.want {
			t.Errorf("anchor(%q) = %q, want %q", c.summary, got, c.want)
		}
	}
}
