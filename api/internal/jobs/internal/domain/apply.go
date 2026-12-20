package domain

import (
	"net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"pracujta/internal/shared/validation"
)

const (
	maxApplyLinkRunes  = 2048
	maxApplyEmailRunes = 254
)

type ApplyKind string

const (
	ApplyKindLink  ApplyKind = "link"
	ApplyKindEmail ApplyKind = "email"
)

func applyKinds() []ApplyKind {
	return []ApplyKind{ApplyKindLink, ApplyKindEmail}
}

func (k ApplyKind) isSupported() bool {
	return slices.Contains(applyKinds(), k)
}

// Apply is where a candidate applies, outside our site: we receive no
// application. The zero value means the employer gave nothing.
type Apply struct {
	Kind  ApplyKind
	Value string
}

type ApplyInput struct {
	Type  string
	Value string
}

func newApply(in *ApplyInput) (Apply, []validation.FieldError) {
	if in == nil {
		return Apply{}, nil
	}

	var problems []validation.FieldError
	kind := ApplyKind(in.Type)
	switch {
	case in.Type == "":
		problems = append(problems, validation.FieldError{Field: "apply.type", Code: validation.CodeRequired})
	case !kind.isSupported():
		problems = append(problems, validation.FieldError{Field: "apply.type", Code: validation.CodeUnknownValue})
	}

	value := strings.TrimSpace(in.Value)
	switch {
	case value == "":
		problems = append(problems, validation.FieldError{Field: "apply.value", Code: validation.CodeRequired})
	case kind == ApplyKindLink:
		if code := checkApplyLink(value); code != "" {
			problems = append(problems, validation.FieldError{Field: "apply.value", Code: code})
		}
	case kind == ApplyKindEmail:
		if code := checkApplyEmail(value); code != "" {
			problems = append(problems, validation.FieldError{Field: "apply.value", Code: code})
		}
	}
	if len(problems) > 0 {
		return Apply{}, problems
	}

	return Apply{Kind: kind, Value: value}, nil
}

// checkApplyLink accepts an https link to a host name, with no user info.
// The link is shown to candidates, so javascript: and markup are refused.
func checkApplyLink(value string) string {
	if utf8.RuneCountInString(value) > maxApplyLinkRunes {
		return validation.CodeTooLong
	}
	if validation.HasFormatCharacter(value) || validation.HasReplacementCharacter(value) {
		return validation.CodeInvalidCharacters
	}
	if hasSpaceOrControl(value) || strings.ContainsAny(value, `"<>`) {
		return validation.CodeInvalidFormat
	}
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return validation.CodeInvalidFormat
	}
	if !isHostName(u.Hostname()) || !hasValidPort(u) {
		return validation.CodeInvalidFormat
	}

	return ""
}

// checkApplyEmail accepts one plain address, with no display name.
func checkApplyEmail(value string) string {
	if utf8.RuneCountInString(value) > maxApplyEmailRunes {
		return validation.CodeTooLong
	}
	if validation.HasFormatCharacter(value) || validation.HasReplacementCharacter(value) {
		return validation.CodeInvalidCharacters
	}
	if hasSpaceOrControl(value) {
		return validation.CodeInvalidFormat
	}
	// A display name or brackets make the parsed address differ from the input.
	addr, err := mail.ParseAddress(value)
	if err != nil || addr.Address != value {
		return validation.CodeInvalidFormat
	}
	if !isHostName(value[strings.LastIndex(value, "@")+1:]) {
		return validation.CodeInvalidFormat
	}

	return ""
}

// isHostName refuses IP addresses and single labels, such as localhost.
func isHostName(host string) bool {
	labels := strings.Split(host, ".")
	if len(labels) < 2 || !strings.ContainsFunc(labels[len(labels)-1], unicode.IsLetter) {
		return false
	}
	for _, label := range labels {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		if strings.ContainsFunc(label, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) && r != '-'
		}) {
			return false
		}
	}

	return true
}

func hasValidPort(u *url.URL) bool {
	if u.Port() == "" {
		return !strings.HasSuffix(u.Host, ":")
	}
	port, err := strconv.Atoi(u.Port())

	return err == nil && port >= 1 && port <= 65535
}

func hasSpaceOrControl(s string) bool {
	return !utf8.ValidString(s) || strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	})
}
