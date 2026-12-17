package domain

import (
	"fmt"
	"slices"
)

type ContractType string

const (
	ContractTypeB2B          ContractType = "b2b"
	ContractTypeEmployment   ContractType = "employment" // known in Poland as UoP
	ContractTypeMandate      ContractType = "mandate"
	ContractTypeSpecificTask ContractType = "specific_task"
	ContractTypeInternship   ContractType = "internship"
)

func contractTypes() []ContractType {
	return []ContractType{
		ContractTypeB2B, ContractTypeEmployment, ContractTypeMandate,
		ContractTypeSpecificTask, ContractTypeInternship,
	}
}

func (t ContractType) isSupported() bool {
	return slices.Contains(contractTypes(), t)
}

// ContractOptionInput is one contract option as sent. A nil Pay means the
// employer gave no pay.
type ContractOptionInput struct {
	Type string
	Pay  *PayInput
}

// ContractOption is one way to be employed. A nil Pay means undisclosed.
type ContractOption struct {
	Type ContractType
	Pay  *Pay
}

// newContractOptions keeps the order given. A posting has at most one option
// per type, so the type list limits the count.
func newContractOptions(inputs []ContractOptionInput) ([]ContractOption, []FieldError) {
	if len(inputs) == 0 {
		return nil, nil
	}
	if len(inputs) > len(contractTypes()) {
		return nil, []FieldError{{Field: "contractOptions", Code: CodeTooLong}}
	}

	options := make([]ContractOption, 0, len(inputs))
	seen := make(map[ContractType]bool, len(inputs))
	var problems []FieldError
	for i, in := range inputs {
		field := fmt.Sprintf("contractOptions[%d]", i)
		contractType := ContractType(in.Type)
		switch {
		case in.Type == "":
			problems = append(problems, FieldError{Field: field + ".type", Code: CodeRequired})
		case !contractType.isSupported():
			problems = append(problems, FieldError{Field: field + ".type", Code: CodeUnknownValue})
		case seen[contractType]:
			problems = append(problems, FieldError{Field: field + ".type", Code: CodeDuplicate})
		}
		seen[contractType] = true

		var pay *Pay
		if in.Pay != nil {
			var payProblems []FieldError
			pay, payProblems = newPay(*in.Pay, field+".pay")
			problems = append(problems, payProblems...)
		}
		options = append(options, ContractOption{Type: contractType, Pay: pay})
	}
	if len(problems) > 0 {
		return nil, problems
	}

	return options, nil
}
