package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello  gopher    \n",
			expected: []string{"hello", "gopher"},
		},
		{
			input:    " \n  SoMe  TEST caseS    \n",
			expected: []string{"some", "test", "cases"},
		},
	}

	cfg := &config{}
	for _, c := range cases {
		actual := cfg.cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("expected %d length but got %d", len(c.expected), len(actual))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("expected %q  but got %q", expectedWord, word)
			}
		}
	}
}
