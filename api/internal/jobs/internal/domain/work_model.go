package domain

import "fmt"

// WorkModel values combine: a posting may offer several.
type WorkModel string

const (
	WorkModelRemote WorkModel = "remote" // all of the work can be done remotely
	WorkModelHybrid WorkModel = "hybrid"
	WorkModelOffice WorkModel = "office"
)

// maxWorkModels is one of each. A longer list gets a single error instead of
// one per item, so a large request cannot cause a huge error response.
const maxWorkModels = 3

// newWorkModels keeps the order that the employer gave.
func newWorkModels(values []string) ([]WorkModel, []FieldError) {
	if len(values) > maxWorkModels {
		return nil, []FieldError{{Field: "workModels", Code: CodeTooLong}}
	}

	var models []WorkModel
	var problems []FieldError
	seen := make(map[WorkModel]bool, len(values))
	for i, v := range values {
		field := fmt.Sprintf("workModels[%d]", i)
		model := WorkModel(v)
		switch {
		case model != WorkModelRemote && model != WorkModelHybrid && model != WorkModelOffice:
			problems = append(problems, FieldError{Field: field, Code: CodeUnknownValue})
		case seen[model]:
			problems = append(problems, FieldError{Field: field, Code: CodeDuplicate})
		default:
			seen[model] = true
			models = append(models, model)
		}
	}

	return models, problems
}
