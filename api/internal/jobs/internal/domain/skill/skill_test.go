package skill_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/jobs/internal/domain/validation"
)

func knownCodes(codes ...string) map[string]struct{} {
	known := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		known[code] = struct{}{}
	}

	return known
}

func generatedCodes(count int) []string {
	codes := make([]string, count)
	for i := range codes {
		codes[i] = fmt.Sprintf("s%d", i+1)
	}

	return codes
}

func TestNew_KeepsOrder(t *testing.T) {
	t.Parallel()

	twenty := generatedCodes(20)
	sixtyFour := strings.Repeat("a", 64)
	tests := []struct {
		name     string
		in       []string
		known    map[string]struct{}
		expected []skill.Code
	}{
		{name: "nil list passes", in: nil, known: nil, expected: nil},
		{name: "empty list passes", in: []string{}, known: nil, expected: nil},
		{name: "one code", in: []string{"go"}, known: knownCodes("go"), expected: []skill.Code{"go"}},
		{name: "codes keep their order", in: []string{"go", "java"}, known: knownCodes("java", "go"), expected: []skill.Code{"go", "java"}},
		{name: "the order is not alphabetical", in: []string{"java", "go", "k8s"}, known: knownCodes("go", "java", "k8s"), expected: []skill.Code{"java", "go", "k8s"}},
		{name: "dashes and digits", in: []string{"apache-spark", "k8s"}, known: knownCodes("apache-spark", "k8s"), expected: []skill.Code{"apache-spark", "k8s"}},
		{name: "64 characters is the limit", in: []string{sixtyFour}, known: knownCodes(sixtyFour), expected: []skill.Code{skill.Code(sixtyFour)}},
		{name: "20 codes is the limit", in: twenty, known: knownCodes(twenty...), expected: toCodes(twenty)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := skill.New(tt.in, tt.known)

			// Then
			assert.Equal(t, tt.expected, actual)
			assert.Empty(t, problems)
		})
	}
}

func TestNew_RejectsBadCode(t *testing.T) {
	t.Parallel()

	field := func(name, code string) validation.FieldError { return validation.FieldError{Field: name, Code: code} }
	tests := []struct {
		name     string
		in       []string
		expected []validation.FieldError
	}{
		{name: "empty code", in: []string{""}, expected: []validation.FieldError{field("skills[0]", "required")}},
		{name: "code of 65 letters", in: []string{strings.Repeat("a", 65)}, expected: []validation.FieldError{field("skills[0]", "too_long")}},
		{name: "code of 65 runes", in: []string{strings.Repeat("ł", 65)}, expected: []validation.FieldError{field("skills[0]", "too_long")}},
		{name: "the length counts runes, not bytes", in: []string{strings.Repeat("ł", 33)}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "uppercase letter", in: []string{"Java"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "plus signs", in: []string{"c++"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "leading dot", in: []string{".net"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "space inside", in: []string{"java script"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "leading space", in: []string{" java"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "trailing space", in: []string{"java "}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "leading dash", in: []string{"-java"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "trailing dash", in: []string{"java-"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "double dash", in: []string{"java--spark"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "a letter outside ASCII", in: []string{"ł"}, expected: []validation.FieldError{field("skills[0]", "invalid_format")}},
		{name: "a NUL byte", in: []string{"go\x00"}, expected: []validation.FieldError{field("skills[0]", "invalid_characters")}},
		{name: "invalid UTF-8", in: []string{"go\xff"}, expected: []validation.FieldError{field("skills[0]", "invalid_characters")}},
		{name: "a line break", in: []string{"go\n"}, expected: []validation.FieldError{field("skills[0]", "invalid_characters")}},
		{name: "a tab", in: []string{"go\t"}, expected: []validation.FieldError{field("skills[0]", "invalid_characters")}},
		{name: "the error names its item", in: []string{"go", "Java"}, expected: []validation.FieldError{field("skills[1]", "invalid_format")}},
		{
			name:     "every bad code is reported",
			in:       []string{"Java", "go", "c++"},
			expected: []validation.FieldError{field("skills[0]", "invalid_format"), field("skills[2]", "invalid_format")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := skill.New(tt.in, knownCodes("go"))

			// Then
			assert.Nil(t, actual)
			assert.Equal(t, tt.expected, problems)
		})
	}
}

func TestNew_RejectsTooMany(t *testing.T) {
	t.Parallel()

	twentyOne := generatedCodes(21)
	withBadCode := append(generatedCodes(20), "Java")
	expected := []validation.FieldError{{Field: "skills", Code: "too_long"}}
	tests := []struct {
		name string
		in   []string
	}{
		{name: "21 codes", in: twentyOne},
		{name: "the list limit comes before the code rules", in: withBadCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := skill.New(tt.in, knownCodes(twentyOne...))

			// Then
			assert.Nil(t, actual)
			assert.Equal(t, expected, problems)
		})
	}
}

func TestNew_RejectsDuplicate(t *testing.T) {
	t.Parallel()

	field := func(name string) validation.FieldError { return validation.FieldError{Field: name, Code: "duplicate"} }
	tests := []struct {
		name     string
		in       []string
		expected []validation.FieldError
	}{
		{name: "a repeat next to the first", in: []string{"go", "go"}, expected: []validation.FieldError{field("skills[1]")}},
		{name: "a repeat after another code", in: []string{"go", "java", "go"}, expected: []validation.FieldError{field("skills[2]")}},
		{name: "every repeat is reported", in: []string{"go", "go", "go"}, expected: []validation.FieldError{field("skills[1]"), field("skills[2]")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := skill.New(tt.in, knownCodes("go", "java"))

			// Then
			assert.Nil(t, actual)
			assert.Equal(t, tt.expected, problems)
		})
	}
}

func TestNew_RejectsUnknown(t *testing.T) {
	t.Parallel()

	field := func(name string) validation.FieldError {
		return validation.FieldError{Field: name, Code: "unknown_value"}
	}
	tests := []struct {
		name     string
		in       []string
		known    map[string]struct{}
		expected []validation.FieldError
	}{
		{name: "a code that no skill has", in: []string{"nope"}, known: knownCodes("go"), expected: []validation.FieldError{field("skills[0]")}},
		{name: "the error names its item", in: []string{"go", "nope"}, known: knownCodes("go"), expected: []validation.FieldError{field("skills[1]")}},
		{name: "every unknown code is reported", in: []string{"nope", "go", "nada"}, known: knownCodes("go"), expected: []validation.FieldError{field("skills[0]"), field("skills[2]")}},
		{name: "a repeated unknown code is unknown each time", in: []string{"nope", "nope"}, known: knownCodes("go"), expected: []validation.FieldError{field("skills[0]"), field("skills[1]")}},
		{name: "no known codes at all", in: []string{"go"}, known: nil, expected: []validation.FieldError{field("skills[0]")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := skill.New(tt.in, tt.known)

			// Then
			assert.Nil(t, actual)
			assert.Equal(t, tt.expected, problems)
		})
	}
}

func TestCodes(t *testing.T) {
	t.Parallel()

	twenty := generatedCodes(20)
	tests := []struct {
		name     string
		in       []string
		expected []string
	}{
		{name: "nil gives none", in: nil, expected: nil},
		{name: "empty list gives none", in: []string{}, expected: nil},
		{name: "codes keep their order", in: []string{"java", "go", "k8s"}, expected: []string{"java", "go", "k8s"}},
		{name: "a repeated code comes once", in: []string{"go", "java", "go"}, expected: []string{"go", "java"}},
		{name: "a code that no skill has is still returned", in: []string{"nope"}, expected: []string{"nope"}},
		{
			name:     "malformed codes are left out",
			in:       []string{"", "Java", "c++", "go\x00", "go\xff", "ł", strings.Repeat("a", 65), "go"},
			expected: []string{"go"},
		},
		{name: "20 codes is the limit", in: twenty, expected: twenty},
		{name: "21 codes give none", in: generatedCodes(21), expected: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := skill.Codes(tt.in)

			// Then
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func FuzzNew(f *testing.F) {
	f.Add("go", "java")
	f.Add("go", "go")
	f.Add("Java", "c++")
	f.Add("go\x00", "go\xff")
	f.Add("ł", strings.Repeat("a", 65))
	f.Add("a-b", "a--b")
	f.Add("-a", "b-")

	f.Fuzz(func(t *testing.T, first, second string) {
		slug := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
		wellFormed := func(code string) bool { return len(code) <= 64 && slug.MatchString(code) }
		in := []string{first, second}

		actual, problems := skill.New(in, knownCodes(first, second))

		if len(problems) > 0 {
			if actual != nil {
				t.Fatalf("refused %q still gave %v", in, actual)
			}
		} else if first == second || !wellFormed(first) || !wellFormed(second) ||
			len(actual) != 2 || string(actual[0]) != first || string(actual[1]) != second {
			t.Fatalf("accepted %q and gave %v", in, actual)
		}

		var expectedCodes []string
		for _, code := range in {
			if wellFormed(code) && !slices.Contains(expectedCodes, code) {
				expectedCodes = append(expectedCodes, code)
			}
		}
		if codes := skill.Codes(in); !slices.Equal(codes, expectedCodes) {
			t.Fatalf("Codes(%q) gave %q, want %q", in, codes, expectedCodes)
		}
	})
}

func toCodes(in []string) []skill.Code {
	codes := make([]skill.Code, len(in))
	for i, code := range in {
		codes[i] = skill.Code(code)
	}

	return codes
}
