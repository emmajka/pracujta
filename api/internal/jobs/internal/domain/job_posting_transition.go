package domain

import (
	"fmt"
	"slices"
)

type Move string

const (
	MoveSubmit  Move = "submit"
	MoveApprove Move = "approve"
	MoveReject  Move = "reject"
)

// Transition says which statuses a move may leave, where it ends and which log
// row it writes. TransitionOf builds a new value on each call, so there is no
// shared table to change.
type Transition struct {
	from []Status
	To   Status
	Kind LogKind
}

// TransitionOf panics for a move that has no row, a programmer error.
func TransitionOf(move Move) Transition {
	switch move {
	case MoveSubmit:
		return Transition{
			from: []Status{StatusDraft},
			To:   StatusPendingReview,
			Kind: LogKindSubmitted,
		}
	case MoveApprove:
		return Transition{
			from: []Status{StatusPendingReview},
			To:   StatusApproved,
			Kind: LogKindApproved,
		}
	case MoveReject:
		return Transition{
			from: []Status{StatusPendingReview},
			To:   StatusDraft,
			Kind: LogKindRejected,
		}
	}

	panic(fmt.Sprintf("no transition for move %q", move))
}

func (t Transition) Allows(status Status) bool {
	return slices.Contains(t.from, status)
}
