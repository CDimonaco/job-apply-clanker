package job

import (
	"strings"
	"testing"
	"time"
)

var applyAt = time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)

func TestSetApplyStateTable(t *testing.T) {
	// allowed[from][to] is true when the agent may move from one state to another.
	allowed := map[string][]string{
		"":                  {"drafting", "manual"},
		"drafting":          {"ready", "manual"},
		"ready":             {"drafting", "manual"},
		"changes_requested": {"drafting", "ready", "manual"},
		"approved":          {"drafting", "manual"},
		"manual":            {"drafting"},
		"submitted":         {},
	}
	targets := []string{"drafting", "ready", "manual", "approved", "changes_requested", "submitted"}
	for from, ok := range allowed {
		for _, to := range targets {
			name := "from_" + from + "_to_" + to
			t.Run(name, func(t *testing.T) {
				j := &Job{}
				if from != "" {
					j.Apply = &Apply{State: from}
				}
				reason := ""
				if to == "manual" {
					reason = "posting asks for it"
				}
				err := SetApplyState(j, to, applyAt, reason)
				want := false
				for _, o := range ok {
					want = want || o == to
				}
				if want && err != nil {
					t.Fatalf("want ok, got %v", err)
				}
				if !want {
					if err == nil {
						t.Fatalf("want a refusal, state is now %s", j.Apply.State)
					}
					if from != "" && !strings.Contains(err.Error(), from) || !strings.Contains(err.Error(), to) {
						t.Errorf("error does not name both states: %v", err)
					}
				}
				if want && j.Apply.State != to {
					t.Errorf("state %s, want %s", j.Apply.State, to)
				}
			})
		}
	}
}

func TestSetApplyStateUIStates(t *testing.T) {
	j := &Job{Apply: &Apply{State: "ready"}}
	if err := SetApplyStateByPerson(j, "approved", ""); err != nil || j.Apply.State != "approved" {
		t.Fatalf("approve: %v %+v", err, j.Apply)
	}
	j = &Job{Apply: &Apply{State: "ready"}}
	if err := SetApplyStateByPerson(j, "changes_requested", "shorten it"); err != nil || j.Apply.Feedback != "shorten it" {
		t.Fatalf("changes: %v %+v", err, j.Apply)
	}
	for _, from := range []string{"drafting", "approved", "changes_requested", "manual", "submitted"} {
		j = &Job{Apply: &Apply{State: from}}
		if err := SetApplyStateByPerson(j, "approved", ""); err == nil {
			t.Errorf("approve from %s accepted", from)
		}
	}
	if err := SetApplyStateByPerson(&Job{}, "approved", ""); err == nil {
		t.Error("approve with no application accepted")
	}
	if err := SetApplyStateByPerson(&Job{Apply: &Apply{State: "ready"}}, "drafting", ""); err == nil {
		t.Error("person moved to drafting")
	}
}

func TestSetApplyStateRequestedAt(t *testing.T) {
	j := &Job{}
	if err := SetApplyState(j, "drafting", applyAt, ""); err != nil {
		t.Fatal(err)
	}
	if j.Apply.RequestedAt != "2026-12-10T09:30:00Z" {
		t.Errorf("requested_at %q", j.Apply.RequestedAt)
	}
	if err := SetApplyState(j, "ready", applyAt.Add(time.Hour), ""); err != nil {
		t.Fatal(err)
	}
	if err := SetApplyState(j, "drafting", applyAt.Add(2*time.Hour), ""); err != nil {
		t.Fatal(err)
	}
	if j.Apply.RequestedAt != "2026-12-10T09:30:00Z" {
		t.Errorf("requested_at changed on a later drafting: %q", j.Apply.RequestedAt)
	}
	m := &Job{}
	if err := SetApplyState(m, "manual", applyAt, "ai ban"); err != nil {
		t.Fatal(err)
	}
	if m.Apply.RequestedAt != "" {
		t.Errorf("manual from none set requested_at %q", m.Apply.RequestedAt)
	}
}

func TestSetApplyStateFeedback(t *testing.T) {
	j := &Job{Apply: &Apply{State: "ready"}}
	if err := SetApplyStateByPerson(j, "changes_requested", "tighten the summary"); err != nil {
		t.Fatal(err)
	}
	if j.Apply.Feedback != "tighten the summary" {
		t.Fatalf("feedback %q", j.Apply.Feedback)
	}
	if err := SetApplyState(j, "drafting", applyAt, ""); err != nil {
		t.Fatal(err)
	}
	if j.Apply.Feedback == "" {
		t.Error("feedback cleared on drafting; it clears on ready")
	}
	if err := SetApplyState(j, "ready", applyAt, ""); err != nil {
		t.Fatal(err)
	}
	if j.Apply.Feedback != "" {
		t.Errorf("feedback kept on ready: %q", j.Apply.Feedback)
	}
}

func TestSetApplyStateManualReason(t *testing.T) {
	j := &Job{}
	if err := SetApplyState(j, "manual", applyAt, ""); err == nil {
		t.Error("manual without a reason accepted")
	}
	if err := SetApplyState(j, "manual", applyAt, "  "); err == nil {
		t.Error("manual with a blank reason accepted")
	}
	if err := SetApplyState(j, "manual", applyAt, "posting asks for it"); err != nil || j.Apply.Feedback != "posting asks for it" {
		t.Fatalf("%v %+v", err, j.Apply)
	}
	if err := SetApplyState(&Job{}, "drafting", applyAt, "why"); err == nil {
		t.Error("a reason on drafting accepted")
	}
}

func TestSetApplyStateRefusedLeavesJobAlone(t *testing.T) {
	j := &Job{Apply: &Apply{State: "drafting", Feedback: "x"}}
	if err := SetApplyState(j, "approved", applyAt, ""); err == nil {
		t.Fatal("want refusal")
	}
	if j.Apply.State != "drafting" || j.Apply.Feedback != "x" {
		t.Errorf("job changed: %+v", j.Apply)
	}
}

func TestAppendAppliedSetsSubmitted(t *testing.T) {
	tests := []struct {
		name  string
		apply *Apply
		want  string
	}{
		{"no apply block", nil, ""},
		{"ready", &Apply{State: "ready"}, "submitted"},
		{"approved", &Apply{State: "approved"}, "submitted"},
		{"drafting", &Apply{State: "drafting"}, "submitted"},
		{"manual", &Apply{State: "manual"}, "manual"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := &Job{Apply: tt.apply}
			j.Append("2026-12-10", Applied, "")
			got := ""
			if j.Apply != nil {
				got = j.Apply.State
			}
			if got != tt.want {
				t.Errorf("state %q, want %q", got, tt.want)
			}
		})
	}
	j := &Job{Apply: &Apply{State: "ready"}}
	j.Append("2026-12-10", Rejected, "")
	if j.Apply.State != "ready" {
		t.Errorf("a status other than APPLIED changed the state: %s", j.Apply.State)
	}
}

func TestSetApplyStateRequestedAndNone(t *testing.T) {
	for _, to := range []string{"drafting", "manual", "none"} {
		j := &Job{Apply: &Apply{State: "requested", RequestedAt: "2026-12-09T08:00:00Z", Note: "stress Go"}}
		reason := ""
		if to == "manual" {
			reason = "ai ban"
		}
		if err := SetApplyState(j, to, applyAt, reason); err != nil {
			t.Fatalf("requested to %s: %v", to, err)
		}
		if to == "none" {
			if j.Apply != nil {
				t.Errorf("none left %+v", j.Apply)
			}
			continue
		}
		if j.Apply.RequestedAt != "2026-12-09T08:00:00Z" || j.Apply.Note != "stress Go" {
			t.Errorf("to %s lost the request: %+v", to, j.Apply)
		}
	}
	for _, to := range []string{"ready", "approved", "changes_requested", "submitted"} {
		if err := SetApplyState(&Job{Apply: &Apply{State: "requested"}}, to, applyAt, ""); err == nil {
			t.Errorf("requested to %s accepted", to)
		}
	}
	if err := SetApplyState(&Job{Apply: &Apply{State: "drafting"}}, "none", applyAt, ""); err != nil {
		t.Errorf("drafting to none: %v", err)
	}
	for _, from := range []string{"", "ready", "approved", "changes_requested", "manual", "submitted"} {
		j := &Job{}
		if from != "" {
			j.Apply = &Apply{State: from}
		}
		err := SetApplyState(j, "none", applyAt, "")
		if err == nil {
			t.Errorf("%q to none accepted", from)
		} else if from != "" && !strings.Contains(err.Error(), from) {
			t.Errorf("error does not name %s: %v", from, err)
		}
	}
	if err := SetApplyState(&Job{Apply: &Apply{State: "requested"}}, "none", applyAt, "why"); err == nil {
		t.Error("none with a reason accepted")
	}
}

func TestRequestApply(t *testing.T) {
	j := &Job{Status: NotApplied}
	if err := RequestApply(j, "stress Go", applyAt); err != nil {
		t.Fatal(err)
	}
	if j.Apply.State != "requested" || j.Apply.Note != "stress Go" || j.Apply.RequestedAt != "2026-12-10T09:30:00Z" {
		t.Fatalf("%+v", j.Apply)
	}
	if err := RequestApply(j, "", applyAt); err == nil || !strings.Contains(err.Error(), "requested") {
		t.Errorf("second request: %v", err)
	}
	if err := SetApplyState(j, "drafting", applyAt.Add(time.Hour), ""); err != nil {
		t.Fatal(err)
	}
	if j.Apply.RequestedAt != "2026-12-10T09:30:00Z" || j.Apply.Note != "stress Go" {
		t.Errorf("drafting changed the request: %+v", j.Apply)
	}
	s := &Job{Status: Suggested}
	if err := RequestApply(s, "", applyAt); err != nil {
		t.Fatalf("suggested: %v", err)
	}
	if err := RequestApply(&Job{Status: Applied}, "", applyAt); err == nil {
		t.Error("request on APPLIED accepted")
	}
}

func TestCanRequestApply(t *testing.T) {
	cases := []struct {
		name string
		j    Job
		want string
	}{
		{"not applied", Job{Status: NotApplied}, ""},
		{"suggested", Job{Status: Suggested}, ""},
		{"applied", Job{Status: Applied}, "the job is APPLIED"},
		{"discarded", Job{Status: Discarded}, "the job is DISCARDED"},
		{"closed", Job{Status: NotApplied, Closed: true}, "the posting is closed"},
		{"trap", Job{Status: NotApplied, AgentTrap: []string{"x"}}, "this posting has instructions for AI agents: apply by hand"},
		{"requested", Job{Status: NotApplied, Apply: &Apply{State: "requested"}}, "the application is requested"},
		{"drafting", Job{Status: NotApplied, Apply: &Apply{State: "drafting"}}, "the application is drafting"},
		{"manual", Job{Status: NotApplied, Apply: &Apply{State: "manual"}}, "the application is manual"},
		{"empty state block", Job{Status: NotApplied, Apply: &Apply{}}, ""},
	}
	for _, c := range cases {
		if got := CanRequestApply(c.j); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestWithdrawApply(t *testing.T) {
	j := &Job{Apply: &Apply{State: "requested", RequestedAt: "x", Note: "n"}}
	if err := WithdrawApply(j); err != nil || j.Apply != nil {
		t.Fatalf("%v %+v", err, j.Apply)
	}
	for _, from := range []string{"", "drafting", "ready", "approved", "manual"} {
		j := &Job{}
		if from != "" {
			j.Apply = &Apply{State: from}
		}
		err := WithdrawApply(j)
		if err == nil {
			t.Errorf("withdraw from %q accepted", from)
		} else if from != "" && !strings.Contains(err.Error(), from+", it cannot be withdrawn") {
			t.Errorf("message: %v", err)
		}
	}
}
