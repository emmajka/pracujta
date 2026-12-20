package domain

import (
	"net/url"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/shared/validation"
)

func TestNewApply(t *testing.T) {
	t.Parallel()

	link := func(value string) Apply { return Apply{Kind: "link", Value: value} }
	email := func(value string) Apply { return Apply{Kind: "email", Value: value} }
	longLink := "https://example.com/" + strings.Repeat("a", 2028)
	longMultibyteLink := "https://example.com/" + strings.Repeat("ł", 2028)
	longEmail := strings.Repeat("a", 242) + "@example.com"
	longMultibyteEmail := strings.Repeat("ł", 242) + "@example.com"
	tests := []struct {
		name     string
		in       *ApplyInput
		expected Apply
	}{
		{name: "nil is absent", in: nil, expected: Apply{}},
		{name: "plain link", in: &ApplyInput{Type: "link", Value: "https://example.com"}, expected: link("https://example.com")},
		{name: "link with a trailing slash", in: &ApplyInput{Type: "link", Value: "https://example.com/"}, expected: link("https://example.com/")},
		{name: "link to a subdomain", in: &ApplyInput{Type: "link", Value: "https://jobs.example.co.uk/a/b"}, expected: link("https://jobs.example.co.uk/a/b")},
		{name: "link with a port", in: &ApplyInput{Type: "link", Value: "https://example.com:8443/jobs"}, expected: link("https://example.com:8443/jobs")},
		{name: "link with a query and a fragment", in: &ApplyInput{Type: "link", Value: "https://example.com/jobs?ref=a&b=2#top"}, expected: link("https://example.com/jobs?ref=a&b=2#top")},
		{name: "link with an escaped space", in: &ApplyInput{Type: "link", Value: "https://example.com/a%20b"}, expected: link("https://example.com/a%20b")},
		{name: "link with non-ASCII host and path", in: &ApplyInput{Type: "link", Value: "https://łł.example/ł"}, expected: link("https://łł.example/ł")},
		{name: "scheme in capitals is kept as sent", in: &ApplyInput{Type: "link", Value: "HTTPS://example.com"}, expected: link("HTTPS://example.com")},
		{name: "link of 2048 runes", in: &ApplyInput{Type: "link", Value: longLink}, expected: link(longLink)},
		{name: "link of 2048 multibyte runes", in: &ApplyInput{Type: "link", Value: longMultibyteLink}, expected: link(longMultibyteLink)},
		{name: "whitespace around a link is trimmed", in: &ApplyInput{Type: "link", Value: " \t\u00a0https://example.com\r\n"}, expected: link("https://example.com")},
		{name: "link is trimmed before counting", in: &ApplyInput{Type: "link", Value: "  " + longLink + "  "}, expected: link(longLink)},
		{name: "link to a punycode host", in: &ApplyInput{Type: "link", Value: "https://xn--p1ai.xn--p1ai/x"}, expected: link("https://xn--p1ai.xn--p1ai/x")},
		{name: "host with hyphens and digits", in: &ApplyInput{Type: "link", Value: "https://jobs-2.ex4mple.com"}, expected: link("https://jobs-2.ex4mple.com")},
		{name: "link with port 1", in: &ApplyInput{Type: "link", Value: "https://example.com:1"}, expected: link("https://example.com:1")},
		{name: "link with port 65535", in: &ApplyInput{Type: "link", Value: "https://example.com:65535"}, expected: link("https://example.com:65535")},
		{name: "plain email", in: &ApplyInput{Type: "email", Value: "jobs@example.com"}, expected: email("jobs@example.com")},
		{name: "email with a plus tag", in: &ApplyInput{Type: "email", Value: "jobs+it@example.com"}, expected: email("jobs+it@example.com")},
		{name: "email with dots", in: &ApplyInput{Type: "email", Value: "first.last@sub.example.co.uk"}, expected: email("first.last@sub.example.co.uk")},
		{name: "email with other allowed symbols", in: &ApplyInput{Type: "email", Value: "a'b_c-d=e@example.com"}, expected: email("a'b_c-d=e@example.com")},
		{name: "email with capitals is kept as sent", in: &ApplyInput{Type: "email", Value: "Jobs@Example.com"}, expected: email("Jobs@Example.com")},
		{name: "email with a non-ASCII local part", in: &ApplyInput{Type: "email", Value: "łł@example.com"}, expected: email("łł@example.com")},
		{name: "email of 254 runes", in: &ApplyInput{Type: "email", Value: longEmail}, expected: email(longEmail)},
		{name: "email of 254 multibyte runes", in: &ApplyInput{Type: "email", Value: longMultibyteEmail}, expected: email(longMultibyteEmail)},
		{name: "whitespace around an email is trimmed", in: &ApplyInput{Type: "email", Value: "\n jobs@example.com \t"}, expected: email("jobs@example.com")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newApply(tt.in)

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNewApply_Rejects(t *testing.T) {
	t.Parallel()

	typeRequired := validation.FieldError{Field: "apply.type", Code: "required"}
	typeUnknown := validation.FieldError{Field: "apply.type", Code: "unknown_value"}
	valueRequired := validation.FieldError{Field: "apply.value", Code: "required"}
	badFormat := []validation.FieldError{{Field: "apply.value", Code: "invalid_format"}}
	tooLong := []validation.FieldError{{Field: "apply.value", Code: "too_long"}}
	badCharacters := []validation.FieldError{{Field: "apply.value", Code: "invalid_characters"}}
	link := func(value string) ApplyInput { return ApplyInput{Type: "link", Value: value} }
	email := func(value string) ApplyInput { return ApplyInput{Type: "email", Value: value} }
	tests := []struct {
		name     string
		in       ApplyInput
		expected []validation.FieldError
	}{
		{name: "type and value missing", in: ApplyInput{}, expected: []validation.FieldError{typeRequired, valueRequired}},
		{name: "type and value blank", in: ApplyInput{Type: "  ", Value: "\t\n\u00a0"}, expected: []validation.FieldError{typeUnknown, valueRequired}},
		{name: "type with surrounding space", in: ApplyInput{Type: " link\n", Value: "https://example.com"}, expected: []validation.FieldError{typeUnknown}},
		{name: "value without type", in: ApplyInput{Value: "https://example.com"}, expected: []validation.FieldError{typeRequired}},
		{name: "format is not checked without a type", in: ApplyInput{Value: "not a link"}, expected: []validation.FieldError{typeRequired}},
		{name: "unknown type", in: ApplyInput{Type: "phone", Value: "123"}, expected: []validation.FieldError{typeUnknown}},
		{name: "type in capitals", in: ApplyInput{Type: "LINK", Value: "https://example.com"}, expected: []validation.FieldError{typeUnknown}},
		{name: "type with a zero width space", in: ApplyInput{Type: "li\u200bnk", Value: "https://example.com"}, expected: []validation.FieldError{typeUnknown}},
		{name: "unknown type without value", in: ApplyInput{Type: "url"}, expected: []validation.FieldError{typeUnknown, valueRequired}},
		{name: "link without value", in: link(""), expected: []validation.FieldError{valueRequired}},
		{name: "email with a blank value", in: email("   "), expected: []validation.FieldError{valueRequired}},

		{name: "link over http", in: link("http://example.com"), expected: badFormat},
		{name: "link over ftp", in: link("ftp://example.com/x"), expected: badFormat},
		{name: "file link", in: link("file:///etc/passwd"), expected: badFormat},
		{name: "javascript link", in: link("javascript:alert(1)"), expected: badFormat},
		{name: "data link", in: link("data:text/html,x"), expected: badFormat},
		{name: "mail link", in: link("mailto:jobs@example.com"), expected: badFormat},
		{name: "phone link", in: link("tel:123"), expected: badFormat},
		{name: "link without a scheme", in: link("example.com/jobs"), expected: badFormat},
		{name: "link with a relative scheme", in: link("//example.com/jobs"), expected: badFormat},
		{name: "link that is only a path", in: link("/jobs"), expected: badFormat},
		{name: "link without slashes", in: link("https:example.com"), expected: badFormat},
		{name: "scheme only", in: link("https://"), expected: badFormat},
		{name: "link without a host", in: link("https:///jobs"), expected: badFormat},
		{name: "link with a port and no host", in: link("https://:443/jobs"), expected: badFormat},
		{name: "link with a user name", in: link("https://user@example.com/"), expected: badFormat},
		{name: "link with a user name and password", in: link("https://user:secret@example.com/"), expected: badFormat},
		{name: "link with an empty user name", in: link("https://@example.com/"), expected: badFormat},
		{name: "link with a port that is not a number", in: link("https://example.com:abc/"), expected: badFormat},
		{name: "link with a broken escape", in: link("https://example.com/%zz"), expected: badFormat},
		{name: "link with an unclosed bracket", in: link("https://[example.com/"), expected: badFormat},
		{name: "link with a space", in: link("https://example.com/a b"), expected: badFormat},
		{name: "two links", in: link("https://example.com https://example.org"), expected: badFormat},
		{name: "link with a line break", in: link("https://example.com/a\nb"), expected: badFormat},
		{name: "link with a tab", in: link("https://example.com/a\tb"), expected: badFormat},
		{name: "link with a no-break space", in: link("https://example.com/a\u00a0b"), expected: badFormat},
		{name: "link with NUL", in: link("https://example.com/\x00"), expected: badFormat},
		{name: "link with delete", in: link("https://example.com/\x7f"), expected: badFormat},
		{name: "link with invalid UTF-8", in: link("https://example.com/\xff"), expected: badFormat},
		{name: "email sent as a link", in: link("jobs@example.com"), expected: badFormat},
		{name: "link with markup as the host", in: link(`https://"><script>alert(1)</script>`), expected: badFormat},
		{name: "link with an angle bracket in the host", in: link("https://exa<mple.com"), expected: badFormat},
		{name: "link with markup in the path", in: link(`https://example.com/"><b>`), expected: badFormat},
		{name: "link with a quote in the query", in: link(`https://example.com/?a="b"`), expected: badFormat},
		{name: "link to a single label", in: link("https://a"), expected: badFormat},
		{name: "link to localhost", in: link("https://localhost"), expected: badFormat},
		{name: "link to a dot", in: link("https://."), expected: badFormat},
		{name: "link to a hyphen", in: link("https://-"), expected: badFormat},
		{name: "link to an IPv4 address", in: link("https://127.0.0.1"), expected: badFormat},
		{name: "link to an IPv6 address", in: link("https://[::1]"), expected: badFormat},
		{name: "link with a trailing dot", in: link("https://example.com."), expected: badFormat},
		{name: "link with an empty label", in: link("https://example..com"), expected: badFormat},
		{name: "link with a label that starts with a hyphen", in: link("https://-a.example.com"), expected: badFormat},
		{name: "link with a label that ends with a hyphen", in: link("https://a-.example.com"), expected: badFormat},
		{name: "link with an underscore in the host", in: link("https://my_team.example.com"), expected: badFormat},
		{name: "link with a symbol in the host", in: link("https://ex!ample.com"), expected: badFormat},
		{name: "link with an empty port", in: link("https://example.com:"), expected: badFormat},
		{name: "link with port 0", in: link("https://example.com:0"), expected: badFormat},
		{name: "link with port 65536", in: link("https://example.com:65536"), expected: badFormat},
		{name: "link with port 99999", in: link("https://example.com:99999"), expected: badFormat},
		{name: "link of 2049 runes", in: link("https://example.com/" + strings.Repeat("a", 2029)), expected: tooLong},
		{name: "link of 2049 multibyte runes", in: link("https://example.com/" + strings.Repeat("ł", 2029)), expected: tooLong},
		{name: "long bad link is only too long", in: link("http://example.com/a " + strings.Repeat("a", 2048)), expected: tooLong},

		{name: "email without an at sign", in: email("jobs.example.com"), expected: badFormat},
		{name: "email without a local part", in: email("@example.com"), expected: badFormat},
		{name: "email without a domain", in: email("jobs@"), expected: badFormat},
		{name: "email with two at signs together", in: email("jobs@@example.com"), expected: badFormat},
		{name: "email with two at signs apart", in: email("a@b@example.com"), expected: badFormat},
		{name: "email with two dots in the domain", in: email("jobs@example..com"), expected: badFormat},
		{name: "email with a leading dot", in: email(".jobs@example.com"), expected: badFormat},
		{name: "email with a dot before the at sign", in: email("jobs.@example.com"), expected: badFormat},
		{name: "email with a trailing dot", in: email("jobs@example.com."), expected: badFormat},
		{name: "email with a display name", in: email("Jobs <jobs@example.com>"), expected: badFormat},
		{name: "email in angle brackets", in: email("<jobs@example.com>"), expected: badFormat},
		{name: "email with a comment", in: email("jobs@example.com(Jobs)"), expected: badFormat},
		{name: "email with a quoted local part", in: email(`"jobs"@example.com`), expected: badFormat},
		{name: "quoted local part with a space", in: email(`"a b"@example.com`), expected: badFormat},
		{name: "email with a mailto prefix", in: email("mailto:jobs@example.com"), expected: badFormat},
		{name: "email in a group", in: email("jobs:a@example.com;"), expected: badFormat},
		{name: "two emails with a comma", in: email("a@example.com,b@example.com"), expected: badFormat},
		{name: "two emails with a semicolon", in: email("a@example.com;b@example.com"), expected: badFormat},
		{name: "email with a trailing comma", in: email("jobs@example.com,"), expected: badFormat},
		{name: "email with a space", in: email("jo bs@example.com"), expected: badFormat},
		{name: "email with an added header", in: email("jobs@example.com\r\nBcc: a@example.com"), expected: badFormat},
		{name: "email with NUL", in: email("jo\x00bs@example.com"), expected: badFormat},
		{name: "email with invalid UTF-8", in: email("jo\xffbs@example.com"), expected: badFormat},
		{name: "link sent as an email", in: email("https://example.com/jobs"), expected: badFormat},
		{name: "email to a single label", in: email("a@b"), expected: badFormat},
		{name: "email to localhost", in: email("a@localhost"), expected: badFormat},
		{name: "email to an IP literal", in: email("a@[127.0.0.1]"), expected: badFormat},
		{name: "email to an IP address", in: email("a@127.0.0.1"), expected: badFormat},
		{name: "email with a symbol in the domain", in: email("a@exa!mple.com"), expected: badFormat},
		{name: "email with a domain that starts with a hyphen", in: email("a@-example.com"), expected: badFormat},
		{name: "email of 255 runes", in: email(strings.Repeat("a", 243) + "@example.com"), expected: tooLong},
		{name: "email of 255 multibyte runes", in: email(strings.Repeat("ł", 243) + "@example.com"), expected: tooLong},
		{name: "link with a zero width space in the path", in: link("https://example.com/a\u200bb"), expected: badCharacters},
		{name: "link with a right-to-left override in the query", in: link("https://example.com/?a=\u202eb"), expected: badCharacters},
		{name: "link with a byte order mark at the start", in: link("\ufeffhttps://example.com"), expected: badCharacters},
		{name: "link with a tag character", in: link("https://example.com/\U000E0041"), expected: badCharacters},
		{name: "link with a zero width joiner in the host", in: link("https://exa\u200dmple.com"), expected: badCharacters},
		{name: "link that is only a zero width space", in: link("\u200b"), expected: badCharacters},
		{name: "email with a zero width space before the at sign", in: email("jobs\u200b@example.com"), expected: badCharacters},
		{name: "email with a right-to-left override in the local part", in: email("jo\u202ebs@example.com"), expected: badCharacters},
		{name: "email with a zero width joiner in the domain", in: email("jobs@exa\u200dmple.com"), expected: badCharacters},
		{name: "link with a replacement character in the path", in: link("https://example.com/a\uFFFDb"), expected: badCharacters},
		{name: "link with a replacement character in the host", in: link("https://exa\uFFFDmple.com"), expected: badCharacters},
		{name: "email with a replacement character in the local part", in: email("jo\uFFFDbs@example.com"), expected: badCharacters},
		{name: "email with a replacement character in the domain", in: email("jobs@exa\uFFFDmple.com"), expected: badCharacters},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newApply(&tt.in)

			// Then
			assert.Equal(t, tt.expected, problems)
			assert.Equal(t, Apply{}, actual)
		})
	}
}

func FuzzNewApply(f *testing.F) {
	f.Add("link", "https://example.com/jobs")
	f.Add("link", "javascript:alert(1)")
	f.Add("link", "https://user@example.com/")
	f.Add("link", "https:///path")
	f.Add("link", "https://example.com/%zz")
	f.Add("email", "jobs@example.com")
	f.Add("email", "Jobs <jobs@example.com>")
	f.Add("email", `"a b"@example.com`)
	f.Add("email", "a\x00@example.com")
	f.Add("link", `https://example.com/"><b>`)
	f.Add("link", "https://localhost")
	f.Add("email", "a@b")
	f.Add("phone", "123")
	f.Add("link", "https://example.com/a\u200bb")
	f.Add("email", "jobs@\u202eexample.com")

	f.Fuzz(func(t *testing.T, applyType, applyValue string) {
		actual, problems := newApply(&ApplyInput{Type: applyType, Value: applyValue})

		if len(problems) > 0 {
			if actual != (Apply{}) || len(problems) > 2 {
				t.Fatalf("a refused %q %q gave %v and %v", applyType, applyValue, actual, problems)
			}

			return
		}
		value := actual.Value
		if value == "" || value != strings.TrimSpace(applyValue) || !utf8.ValidString(value) {
			t.Fatalf("accepted value %q was sent as %q", value, applyValue)
		}
		if strings.ContainsFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
			t.Fatalf("accepted value has a space or control character: %q", value)
		}
		if strings.ContainsAny(value, `"<>`) {
			t.Fatalf("accepted value can break out of markup: %q", value)
		}
		if strings.ContainsFunc(value, func(r rune) bool { return unicode.Is(unicode.Cf, r) }) {
			t.Fatalf("accepted value has a format character: %q", value)
		}
		switch actual.Kind {
		case "link":
			u, err := url.Parse(value)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
				t.Fatalf("accepted link is not a plain https link: %q", value)
			}
			if utf8.RuneCountInString(value) > 2048 {
				t.Fatalf("accepted link is too long: %q", value)
			}
		case "email":
			at := strings.LastIndex(value, "@")
			if at < 1 || at == len(value)-1 || utf8.RuneCountInString(value) > 254 {
				t.Fatalf("accepted email is not an address within the limit: %q", value)
			}
		default:
			t.Fatalf("accepted kind is %q", actual.Kind)
		}
	})
}
