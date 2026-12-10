package job

import (
	"fmt"
	"strings"
	"time"
)

var (
	agentMoves = map[string][]string{
		"":                  {"drafting", "manual"},
		"drafting":          {"ready", "manual"},
		"ready":             {"drafting", "manual"},
		"changes_requested": {"drafting", "ready", "manual"},
		"approved":          {"drafting", "manual"},
		"manual":            {"drafting"},
	}
	personMoves = map[string][]string{"ready": {"approved", "changes_requested"}}
)

// SetApplyState moves the application along the moves the agent may make.
// A reason is required for manual and refused for any other state.
func SetApplyState(j *Job, to string, at time.Time, reason string) error {
	if err := checkReason(to, reason); err != nil {
		return err
	}
	if err := checkMove(j, agentMoves, to); err != nil {
		return err
	}
	if j.Apply == nil {
		j.Apply = &Apply{}
	}
	switch to {
	case "drafting":
		if j.Apply.RequestedAt == "" {
			j.Apply.RequestedAt = at.UTC().Format(time.RFC3339)
		}
	case "ready":
		j.Apply.Feedback = ""
	case "manual":
		j.Apply.Feedback = strings.TrimSpace(reason)
	}
	j.Apply.State = to
	return nil
}

// SetApplyStateByPerson applies a decision made in the review page: approved,
// or changes_requested with the comment as feedback.
func SetApplyStateByPerson(j *Job, to, feedback string) error {
	if err := checkMove(j, personMoves, to); err != nil {
		return err
	}
	j.Apply.State = to
	if to == "changes_requested" {
		j.Apply.Feedback = feedback
	}
	return nil
}

func checkReason(to, reason string) error {
	blank := strings.TrimSpace(reason) == ""
	switch {
	case to == "manual" && blank:
		return fmt.Errorf("state manual needs a reason")
	case to != "manual" && reason != "":
		return fmt.Errorf("a reason is only for state manual")
	}
	return nil
}

func checkMove(j *Job, moves map[string][]string, to string) error {
	from := ""
	if j.Apply != nil {
		from = j.Apply.State
		if from == "requested" {
			from = ""
		}
	}
	for _, ok := range moves[from] {
		if ok == to {
			return nil
		}
	}
	if from == "" {
		return fmt.Errorf("the application has not been started, it cannot move to %s", to)
	}
	return fmt.Errorf("the application is %s, it cannot move to %s", from, to)
}
