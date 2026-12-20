package validation_test

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/shared/validation"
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
		{name: "zero width space only is absent", in: new("\u200b"), maxRunes: 10, expected: ""},
		{name: "byte order mark only is absent", in: new("\ufeff"), maxRunes: 10, expected: ""},
		{name: "invisible characters mixed with spaces only is absent", in: new("\u200b \u200d\t\ufeff"), maxRunes: 10, expected: ""},
		{name: "invisible longer than the limit is absent", in: new(strings.Repeat("\u200b", 50)), maxRunes: 10, expected: ""},
		{name: "a direction control alone is absent, nothing is stored", in: new("\u202e"), maxRunes: 10, expected: ""},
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
		{name: "zero width space inside is kept", in: new("a\u200bb"), maxRunes: 10, expected: "a\u200bb"},
		{name: "zero width non-joiner inside is kept", in: new("a\u200cb"), maxRunes: 10, expected: "a\u200cb"},
		{name: "soft hyphen inside is kept", in: new("a\u00adb"), maxRunes: 10, expected: "a\u00adb"},
		{name: "emoji variation selector is kept", in: new("\u2764\ufe0f"), maxRunes: 10, expected: "\u2764\ufe0f"},
		{name: "variation selector supplement is kept", in: new("a\U000E0100"), maxRunes: 10, expected: "a\U000E0100"},
		{name: "invisible character at the edge is kept as sent", in: new("\u200bAcme"), maxRunes: 10, expected: "\u200bAcme"},
		{name: "line separator at the edge is trimmed", in: new("a\u2028"), maxRunes: 10, expected: "a"},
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
		{name: "left-to-right embedding", in: "a\u202ab", maxRunes: 10, expected: invalid},
		{name: "right-to-left override", in: "a\u202eb", maxRunes: 10, expected: invalid},
		{name: "right-to-left override where line breaks are allowed", in: "a\u202eb", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "left-to-right isolate", in: "a\u2066b", maxRunes: 10, expected: invalid},
		{name: "pop directional isolate", in: "a\u2069b", maxRunes: 10, expected: invalid},
		{name: "left-to-right mark", in: "a\u200eb", maxRunes: 10, expected: invalid},
		{name: "right-to-left mark", in: "a\u200fb", maxRunes: 10, expected: invalid},
		{name: "Arabic letter mark", in: "a\u061cb", maxRunes: 10, expected: invalid},
		{name: "direction control at the end", in: "ab\u202e", maxRunes: 10, expected: invalid},
		{name: "language tag", in: "a\U000E0001b", maxRunes: 10, expected: invalid},
		{name: "tag letter", in: "a\U000E0041b", maxRunes: 10, expected: invalid},
		{name: "cancel tag", in: "a\U000E007Fb", maxRunes: 10, expected: invalid},
		{name: "visible text hiding a sentence in tag characters", in: "Go\U000E0048\U000E0069", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "line separator in a one line field", in: "a\u2028b", maxRunes: 10, expected: invalid},
		{name: "paragraph separator in a one line field", in: "a\u2029b", maxRunes: 10, expected: invalid},
		{name: "line separator where line breaks are allowed", in: "a\u2028b", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "paragraph separator where line breaks are allowed", in: "a\u2029b", maxRunes: 10, allowLineBreaks: true, expected: invalid},
		{name: "replacement character inside text", in: "a\uFFFDb", maxRunes: 10, expected: invalid},
		{name: "only a replacement character", in: "\uFFFD", maxRunes: 10, expected: invalid},
		{name: "replacement character where line breaks are allowed", in: "a\n\uFFFD", maxRunes: 10, allowLineBreaks: true, expected: invalid},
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

func TestHasFormatCharacter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "empty", in: ""},
		{name: "plain text", in: "abc"},
		{name: "a letter outside ASCII", in: "ł"},
		{name: "emoji", in: "\U0001F469"},
		{name: "space", in: "a b"},
		{name: "emoji variation selector", in: "\u2764\ufe0f"},
		{name: "invalid UTF-8", in: "a\xff"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := validation.HasFormatCharacter(tt.in)

			// Then
			assert.False(t, actual, "HasFormatCharacter(%q)", tt.in)
		})
	}
}

func TestHasFormatCharacter_Finds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "zero width space", in: "a\u200bb"},
		{name: "zero width joiner", in: "a\u200db"},
		{name: "byte order mark", in: "\ufeffa"},
		{name: "soft hyphen", in: "a\u00adb"},
		{name: "right-to-left override", in: "a\u202e"},
		{name: "left-to-right isolate", in: "a\u2066b"},
		{name: "Arabic letter mark", in: "a\u061cb"},
		{name: "tag letter", in: "a\U000E0041"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := validation.HasFormatCharacter(tt.in)

			// Then
			assert.True(t, actual, "HasFormatCharacter(%q)", tt.in)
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
	f.Add("\u202e", false)
	f.Add("\u200b", true)
	f.Add("a\u2028b", true)
	f.Add("\U000E0041", false)
	f.Add("a\u200db", false)
	f.Add("a\uFFFDb", false)

	f.Fuzz(func(t *testing.T, in string, allowLineBreaks bool) {
		actual, problems := validation.OptionalText("field", &in, 20, allowLineBreaks)

		if len(problems) > 0 {
			if actual != "" || len(problems) != 1 {
				t.Fatalf("a refused %q gave %q and %v", in, actual, problems)
			}

			return
		}
		if actual == "" {
			if strings.ContainsFunc(strings.TrimSpace(in), func(r rune) bool {
				return !unicode.IsSpace(r) && !unicode.Is(unicode.Cf, r)
			}) {
				t.Fatalf("text %q with a visible character became empty", in)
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
			if isHiddenOrSeparator(r) {
				t.Fatalf("accepted text has a direction control, a tag or a separator: %q", actual)
			}
			if r == '\uFFFD' {
				t.Fatalf("accepted text has a replacement character: %q", actual)
			}
		}
		if !strings.ContainsFunc(actual, func(r rune) bool {
			return !unicode.IsSpace(r) && !unicode.Is(unicode.Cf, r)
		}) {
			t.Fatalf("accepted text has nothing visible: %q", actual)
		}
	})
}

func isHiddenOrSeparator(r rune) bool {
	return r == '\u061c' || r == '\u200e' || r == '\u200f' ||
		(r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069') ||
		r == '\u2028' || r == '\u2029' || (r >= 0xE0000 && r <= 0xE007F)
}

func TestHasReplacementCharacter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "empty", in: ""},
		{name: "plain text", in: "abc"},
		{name: "a letter outside ASCII", in: "ł"},
		{name: "emoji", in: "\U0001F469"},
		{name: "byte that is not UTF-8 is not the character", in: "a\xff"},
		{name: "zero width space", in: "a\u200bb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := validation.HasReplacementCharacter(tt.in)

			// Then
			assert.False(t, actual, "HasReplacementCharacter(%q)", tt.in)
		})
	}
}

func TestHasReplacementCharacter_Finds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "only the character", in: "\uFFFD"},
		{name: "inside text", in: "a\uFFFDb"},
		{name: "at the start", in: "\uFFFDab"},
		{name: "at the end", in: "ab\uFFFD"},
		{name: "after a four byte rune", in: "\U0001F469\uFFFD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := validation.HasReplacementCharacter(tt.in)

			// Then
			assert.True(t, actual, "HasReplacementCharacter(%q)", tt.in)
		})
	}
}
