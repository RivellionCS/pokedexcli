package main

import "testing"

func TestCleanInput(t *testing.T) {
cases := []struct {
	input string
	expected []string
}{
	{
		input: "  hello world  ",
		expected: []string{"hello", "world"},
	},
	{
		input: "this is a test",
		expected: []string{"this", "is", "a", "test"},
	},
	{
		input: " finaltest  ",
		expected: []string{"finaltest"},
	},
}
	for _, c := range cases {
		actual := cleanInput(c.input)
		expected := c.expected
		if len(actual) != len(expected) {
			t.Errorf("Error the lengths do not match actual: %s length: %d, expected: %s length: %d", actual, len(actual), expected, len(expected))
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Error the words do not match actual: %s, expected: %s", word, expectedWord)
			}
		}
	}
}