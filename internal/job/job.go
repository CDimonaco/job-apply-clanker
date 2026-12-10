// Package job defines the job file format: types, encoding, ids and validation.
package job

import (
	"fmt"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"
)

type Status string

const (
	Suggested  Status = "SUGGESTED"
	NotApplied Status = "NOT_APPLIED"
	Applied    Status = "APPLIED"
	InProgress Status = "IN_PROGRESS"
	Offer      Status = "OFFER"
	Rejected   Status = "REJECTED"
	Declined   Status = "DECLINED"
	Discarded  Status = "DISCARDED"
)

var Statuses = []Status{Suggested, NotApplied, Applied, InProgress, Offer, Rejected, Declined, Discarded}

func (s Status) Valid() bool { return slices.Contains(Statuses, s) }

var (
	ATSValues    = []string{"ashby", "greenhouse", "lever", "workday", "other"}
	SourceValues = []string{"ett", "extra", "manual", "search"}
	RemoteValues = []string{"remote", "hybrid", "onsite"}
	PeriodValues = []string{"year", "month", "hour"}
	ApplyStates  = []string{"requested", "drafting", "ready", "approved", "changes_requested", "submitted", "manual"}
	RegionCodes  = []string{"EU", "EMEA", "AMER", "GLOBAL"}
)

// Date is a calendar date written as YYYY-MM-DD.
type Date string

const dateLayout = "2006-01-02"

func DateOf(t time.Time) Date { return Date(t.Format(dateLayout)) }

func (d Date) Valid() bool {
	_, err := time.Parse(dateLayout, string(d))
	return err == nil
}

// MarshalYAML keeps dates unquoted: a plain string that looks like a date
// would otherwise be quoted to stay a string.
func (d Date) MarshalYAML() (any, error) {
	if !d.Valid() {
		return string(d), nil
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!timestamp", Value: string(d)}, nil
}

type Job struct {
	ID           string         `yaml:"id" json:"id"`
	Company      string         `yaml:"company" json:"company"`
	Title        string         `yaml:"title" json:"title"`
	URL          string         `yaml:"url" json:"url"`
	ATS          string         `yaml:"ats" json:"ats"`
	ATSRef       string         `yaml:"ats_ref" json:"ats_ref"`
	Source       string         `yaml:"source" json:"source"`
	Locations    []string       `yaml:"locations,flow" json:"locations"`
	LocationsRaw string         `yaml:"locations_raw,omitempty" json:"locations_raw,omitempty"`
	Remote       string         `yaml:"remote" json:"remote"`
	Comp         Comp           `yaml:"comp" json:"comp"`
	Status       Status         `yaml:"status" json:"status"`
	Apply        *Apply         `yaml:"apply" json:"apply"`
	History      []HistoryEntry `yaml:"history" json:"history"`
	FirstSeen    Date           `yaml:"first_seen" json:"first_seen"`
	LastSeen     Date           `yaml:"last_seen" json:"last_seen"`
	Closed       bool           `yaml:"closed" json:"closed"`
	AgentTrap    []string       `yaml:"agent_trap,omitempty,flow" json:"agent_trap,omitempty"`
}

type Comp struct {
	Min      *int64  `yaml:"min" json:"min"`
	Max      *int64  `yaml:"max" json:"max"`
	Currency *string `yaml:"currency" json:"currency"`
	Period   string  `yaml:"period" json:"period"`
	Raw      string  `yaml:"raw" json:"raw"`
}

type HistoryEntry struct {
	At     Date   `yaml:"at" json:"at"`
	Status Status `yaml:"status" json:"status"`
	Note   string `yaml:"note,omitempty" json:"note,omitempty"`
}

type Apply struct {
	State       string `yaml:"state" json:"state"`
	RequestedAt string `yaml:"requested_at,omitempty" json:"requested_at,omitempty"`
	Note        string `yaml:"note,omitempty" json:"note,omitempty"`
	CV          string `yaml:"cv,omitempty" json:"cv,omitempty"`
	Answers     string `yaml:"answers,omitempty" json:"answers,omitempty"`
	Feedback    string `yaml:"feedback,omitempty" json:"feedback,omitempty"`
}

type compFlow Comp

func (c Comp) MarshalYAML() (any, error) { return flowNode(compFlow(c)) }

type historyFlow HistoryEntry

func (h HistoryEntry) MarshalYAML() (any, error) { return flowNode(historyFlow(h)) }

func flowNode(v any) (*yaml.Node, error) {
	var n yaml.Node
	if err := n.Encode(v); err != nil {
		return nil, err
	}
	n.Style = yaml.FlowStyle
	return &n, nil
}

// Append adds a history entry; it is the only way commands change history.
func (j *Job) Append(at Date, status Status, note string) {
	j.Status = status
	j.History = append(j.History, HistoryEntry{At: at, Status: status, Note: note})
	if status == Applied && j.Apply != nil && j.Apply.State != "manual" {
		j.Apply.State = "submitted"
	}
}

// SameStatusError is what a status change to the current status returns.
type SameStatusError struct{ Status Status }

func (e SameStatusError) Error() string {
	return fmt.Sprintf("status is already %s; use \"clanker job note\" to add a note", e.Status)
}

// DescriptionBody is the body of a new job file.
const DescriptionBody = "\n## Description\n"
