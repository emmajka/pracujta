package validation_test

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/validation"
)

func TestOptionalText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		in              *string
		maxRunes        int
		allowLineBreaks bool
		expected        string
	}{
		{name: "nil is absent", in: nil, maxRunes: 10, expected: ""},
		{name: "empty is absent", in: new(""), maxRunes: 10, expected: ""},
		{name: "spaces only is absent", in: new("   "), maxRunes: 10, expected: ""},
		{name: "tabs and line breaks only is absent", in: new("\t\r\n\n"), maxRunes: 10, expected: ""},
		{name: "Unicode spaces only is absent", in: new("\u00a0\u2003\u3000"), maxRunes: 10, expected: ""},
		{name: "blank longer than the limit is absent", in: new(strings.Repeat(" ", 50)), maxRunes: 10, expected: ""},
		{name: "plain text", in: new("Acme"), maxRunes: 10, expected: "Acme"},
		{name: "surrounding whitespace is trimmed", in: new(" \t\r\nAcme \t\r\n"), maxRunes: 10, expected: "Acme"},
		{name: "surrounding Unicode spaces are trimmed", in: new("\u00a0\u2003Acme\u3000"), maxRunes: 10, expected: "Acme"},
		{name: "inner spaces are kept", in: new("Acme   Ltd"), maxRunes: 20, expected: "Acme   Ltd"},
		{name: "inner no-break space is kept", in: new("Acme\u00a0Ltd"), maxRunes: 20, expected: "Acme\u00a0Ltd"},
		{name: "punctuation and symbols are kept", in: new(`A&B "C" 100% @#`), maxRunes: 20, expected: `A&B "C" 100% @#`},
		{name: "markup is kept as plain text", in: new("<b>x</b>"), maxRunes: 20, expected: "<b>x</b>"},
		{name: "multibyte letters are kept", in: new("łé"), maxRunes: 10, expected: "łé"},
		{
			name:     "emoji joined with a zero width joiner is kept",
			in:       new("\U0001F469\u200d\U0001F4BB"),
			maxRunes: 10,
			expected: "\U0001F469\u200d\U0001F4BB",
		},
		{name: "text at the limit", in: new("abcde"), maxRunes: 5, expected: "abcde"},
		{name: "two byte runes at the limit", in: new("łłłłł"), maxRunes: 5, expected: "łłłłł"},
		{name: "four byte runes at the limit", in: new(strings.Repeat("🙂", 5)), maxRunes: 5, expected: strings.Repeat("🙂", 5)},
		{name: "trimmed before counting", in: new("   abcde   "), maxRunes: 5, expected: "abcde"},
		{name: "line feed", in: new("a\nb"), maxRunes: 10, allowLineBreaks: true, expected: "a\nb"},
		{name: "carriage return and line feed", in: new("a\r\nb"), maxRunes: 10, allowLineBreaks: true, expected: "a\r\nb"},
		{name: "lone carriage return", in: new("a\rb"), maxRunes: 10, allowLineBreaks: true, expected: "a\rb"},
		{name: "inner tab", in: new("a\tb"), maxRunes: 10, allowLineBreaks: true, expected: "a\tb"},
		{name: "empty lines between paragraphs", in: new("a\n\n\nb"), maxRunes: 10, allowLineBreaks: true, expected: "a\n\n\nb"},
		{name: "line breaks count towards the limit", in: new("a\n\n\nb"), maxRunes: 5, allowLineBreaks: true, expected: "a\n\n\nb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := validation.OptionalText("field", tt.in, tt.maxRunes, tt.allowLineBreaks)

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestOptionalText_Rejects(t *testing.T) {
	t.Parallel()

	tooLong := []validation.FieldError{{Field: "field", Code: "too_long"}}
	invalid := []validation.FieldError{{Field: "field", Code: "invalid_characters"}}
	tests := []struct {
		name            string
		in              string
		maxRunes        int
		allowLineBreaks bool
		expected        []validation.FieldError
	}{
		{name: "one rune over the limit", in: "abcdef", maxRunes: 5, expected: tooLong},
		{name: "two byte runes over the limit", in: "łłłłłł", maxRunes: 5, expected: tooLong},
		{name: "four byte runes over the limit", in: strings.Repeat("🙂", 6), maxRunes: 5, expected: tooLong},
		{name: "inner spaces count towards the limit", in: "a    b", maxRunes: 5, expected: tooLong},
		{name: "a combining mark is a rune of its own", in: "e\u0301", maxRunes: 1, expected: tooLong},
		{name: "far over the limit", in: strings.Repeat("a", 100000), maxRunes: 5, expected: tooLong},
		{name: "too long and with NUL is only too long", in: "abc\x00def", maxRunes: 5, expected: tooLong},
		{name: "NUL", in: "a\x00b", maxRunes: 10, expected: invalid},
		{name: "NUL at the end", in: "ab\x00", maxRunes: 10, expected: invalid},
		{name: "NUL where line breaks are allowed", in: "a\x00b", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "bell", in: "a\x07b", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "backspace", in: "a\bb", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "vertical tab", in: "a\vb", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "form feed", in: "a\fb", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "escape sequence", in: "a\x1b[31mb", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "delete", in: "a\x7fb", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "next line control", in: "a\u0085b", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "last C1 control", in: "a\u009fb", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "line feed in a one line field", in: "a\nb", maxRunes: 10, expected: invalid},
		{name: "carriage return in a one line field", in: "a\rb", maxRunes: 10, expected: invalid},
		{name: "tab in a one line field", in: "a\tb", maxRunes: 10, expected: invalid},
		{name: "byte that is never valid UTF-8", in: "a\xffb", maxRunes: 10, expected: invalid},
		{name: "cut off UTF-8 sequence", in: "a\xc5", maxRunes: 10, expected: invalid},
		{name: "encoded surrogate", in: "a\xed\xa0\x80", maxRunes: 10, expected: invalid},
		{name: "overlong encoding", in: "a\xc0\xaf", maxRunes: 10, expected: invalid},
		{name: "invalid UTF-8 where line breaks are allowed", in: "a\n\xff", maxRunes: 10, allowLineBreaks: true, expected: invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := validation.OptionalText("field", &tt.in, tt.maxRunes, tt.allowLineBreaks)

			// Then
			assert.Equal(t, tt.expected, problems)
			assert.Empty(t, actual)
		})
	}
}

func FuzzOptionalText(f *testing.F) {
	f.Add("Acme", false)
	f.Add("  a\r\nb\tc  ", true)
	f.Add("a\nb", false)
	f.Add("a\x00b", true)
	f.Add("a\x07b", false)
	f.Add("\u00a0ł\u3000", false)
	f.Add("a\xff", true)
	f.Add(strings.Repeat("ł", 21), false)

	f.Fuzz(func(t *testing.T, in string, allowLineBreaks bool) {
		actual, problems := validation.OptionalText("field", &in, 20, allowLineBreaks)

		if len(problems) > 0 {
			if actual != "" || len(problems) != 1 {
				t.Fatalf("a refused %q gave %q and %v", in, actual, problems)
			}

			return
		}
		if actual != strings.TrimSpace(in) {
			t.Fatalf("accepted text %q was changed to %q", in, actual)
		}
		if !utf8.ValidString(actual) || utf8.RuneCountInString(actual) > 20 {
			t.Fatalf("accepted text is not valid UTF-8 within the limit: %q", actual)
		}
		for _, r := range actual {
			lineBreak := r == '\n' || r == '\r' || r == '\t'
			if unicode.IsControl(r) && (!allowLineBreaks || !lineBreak) {
				t.Fatalf("accepted text has a control character: %q", actual)
			}
		}
	})
}
