package main

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/place"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const (
	fromJobs   = "jobs"
	fromBoards = "boards.txt"
)

// board is a job board the workspace knows. org keeps the case it was first
// written in, since only the id is case-insensitive.
type board struct {
	id, ats, org, company string
	sources               []string
}

type knownBoards struct {
	boards []*board
	// unknown are lines of boards.txt that are not a board link.
	unknown []string
	// have holds "<ats>:<posting id>" of every job, whatever its status.
	have map[string]bool
}

func (k *knownBoards) add(link, source, company string) {
	id, ok := ats.BoardID(link)
	if !ok {
		return
	}
	i := slices.IndexFunc(k.boards, func(b *board) bool { return b.id == id })
	if i < 0 {
		name, org, _ := ats.Detect(link)
		k.boards = append(k.boards, &board{id: id, ats: name, org: org, company: company})
		i = len(k.boards) - 1
	}
	b := k.boards[i]
	if b.company == "" {
		b.company = company
	}
	if !slices.Contains(b.sources, source) {
		b.sources = append(b.sources, source)
	}
}

// loadBoards lists the boards the jobs name and boards.txt holds.
func loadBoards(ws *workspace.Workspace) (*knownBoards, error) {
	k := &knownBoards{have: map[string]bool{}}
	ids, err := ws.JobIDs()
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		j, _, err := ws.ReadJob(id)
		if err != nil {
			return nil, fmt.Errorf("%w (run \"clanker validate\")", err)
		}
		k.have[j.ATS+":"+j.ATSRef] = true
		if ats.Supported(j.ATS) {
			k.add(j.URL, fromJobs, j.Company)
		}
	}
	links, err := ws.BoardLinks()
	if err != nil {
		return nil, err
	}
	for _, l := range links {
		if _, ok := ats.BoardID(l); !ok {
			k.unknown = append(k.unknown, l)
			continue
		}
		k.add(l, fromBoards, "")
	}
	sort.Slice(k.boards, func(x, y int) bool { return k.boards[x].id < k.boards[y].id })
	return k, nil
}

func newBoardCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "board",
		Short: "List, add and scan company job boards",
		RunE: func(cmd *cobra.Command, argv []string) error {
			if len(argv) > 0 {
				return usageError{fmt.Errorf("unknown command %q for \"clanker board\"", argv[0])}
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(newBoardListCmd(a), newBoardAddCmd(a), newBoardScanCmd(a))
	return cmd
}

type boardItem struct {
	Board   string   `json:"board"`
	Sources []string `json:"sources"`
}

type boardListOutput struct {
	Boards  []boardItem `json:"boards"`
	Unknown []string    `json:"unknown"`
}

func newBoardListCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the known boards and where each comes from",
		Long:  "A board is known when a job of the workspace is on it or when its link is in boards.txt.",
		Args:  args(0),
		RunE: func(*cobra.Command, []string) error {
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			k, err := loadBoards(ws)
			if err != nil {
				return err
			}
			out := boardListOutput{Boards: []boardItem{}, Unknown: append([]string{}, k.unknown...)}
			for _, b := range k.boards {
				out.Boards = append(out.Boards, boardItem{b.id, b.sources})
			}
			return a.print(out, func(w io.Writer) error {
				tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
				_, _ = fmt.Fprintln(tw, "BOARD\tFROM")
				for _, b := range out.Boards {
					_, _ = fmt.Fprintf(tw, "%s\t%s\n", b.Board, strings.Join(b.Sources, ", "))
				}
				for _, u := range out.Unknown {
					_, _ = fmt.Fprintf(tw, "%s\tnot a board link, ignored\n", u)
				}
				return tw.Flush()
			})
		},
	}
}

type boardAddOutput struct {
	Board    string `json:"board"`
	Link     string `json:"link"`
	Added    bool   `json:"added"`
	Postings int    `json:"postings"`
}

func newBoardAddCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "add <link>",
		Short: "Add a board to boards.txt from its link or the link of a posting on it",
		Long: "Accepts a link of Ashby, Greenhouse or Lever. The board is read once to check that it exists, " +
			"and written to boards.txt unless it is there already.",
		Args: args(1),
		RunE: func(_ *cobra.Command, argv []string) error {
			link := strings.TrimSpace(argv[0])
			id, ok := ats.BoardID(link)
			if !ok {
				return usageError{fmt.Errorf("%q is not an Ashby, Greenhouse or Lever board or posting link (supported: jobs.ashbyhq.com, boards.greenhouse.io, job-boards.greenhouse.io, jobs.lever.co)", link)}
			}
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			name, org, _ := ats.Detect(link)
			postings, err := a.ats.ListBoard(a.ctx, name, org)
			if err != nil {
				return err
			}
			boardLink := ats.BoardLink(name, org)
			added, err := ws.AddBoardLink(boardLink, func(existing string) bool {
				other, ok := ats.BoardID(existing)
				return ok && other == id
			})
			if err != nil {
				return err
			}
			out := boardAddOutput{Board: id, Link: boardLink, Added: added, Postings: len(postings)}
			return a.print(out, func(w io.Writer) error {
				verb := "added"
				if !added {
					verb = "already in boards.txt"
				}
				_, err := fmt.Fprintf(w, "%s: %s, %d open postings\n", id, verb, len(postings))
				return err
			})
		},
	}
}

type scanPosting struct {
	Board     string   `json:"board"`
	Company   string   `json:"company"`
	Title     string   `json:"title"`
	URL       string   `json:"url"`
	Location  string   `json:"location"`
	Locations []string `json:"locations"`
	Remote    string   `json:"remote"`
	Published string   `json:"published"`
}

type scanFailure struct {
	Board string `json:"board"`
	Error string `json:"error"`
}

type scanOutput struct {
	Postings []scanPosting `json:"postings"`
	Failed   []scanFailure `json:"failed"`
	Boards   int           `json:"boards"`
}

// scanKeeps tells whether a posting is open to country: one of its places
// covers the country (see place.Covers), or it has none.
func scanKeeps(locations []string, country string) bool {
	return len(locations) == 0 || slices.ContainsFunc(locations, func(l string) bool {
		return place.Covers(l, country)
	})
}

func newBoardScanCmd(a *app) *cobra.Command {
	var (
		country string
		only    []string
	)
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "List the open postings of the known boards that the workspace does not have",
		Long: "Reads every known board, one after the other, and lists the open postings whose ATS id is not in any job, " +
			"discarded jobs included. Nothing is written. Exits 1 when a board failed, after listing the others.",
		Args: args(0),
		RunE: func(*cobra.Command, []string) error {
			country = strings.ToUpper(strings.TrimSpace(country))
			if country != "" && !job.ValidLocation(country) {
				return usageError{fmt.Errorf("unknown country %q (want two letters, or one of %s)", country, strings.Join(job.RegionCodes, ", "))}
			}
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			k, err := loadBoards(ws)
			if err != nil {
				return err
			}
			boards := k.boards
			if len(only) > 0 {
				boards = nil
				for _, o := range only {
					i := slices.IndexFunc(k.boards, func(b *board) bool { return b.id == strings.ToLower(strings.TrimSpace(o)) })
					if i < 0 {
						return usageError{fmt.Errorf("%q is not a known board (see \"clanker board list\")", o)}
					}
					if !slices.Contains(boards, k.boards[i]) {
						boards = append(boards, k.boards[i])
					}
				}
			}
			out := scanOutput{Postings: []scanPosting{}, Failed: []scanFailure{}, Boards: len(boards)}
			for _, b := range boards {
				if err := a.ctx.Err(); err != nil {
					return err
				}
				postings, err := a.ats.ListBoard(a.ctx, b.ats, b.org)
				if err != nil {
					out.Failed = append(out.Failed, scanFailure{b.id, err.Error()})
					continue
				}
				company := b.company
				if company == "" {
					company = b.org
				}
				for _, p := range postings {
					if k.have[b.ats+":"+p.ID] || country != "" && !scanKeeps(p.Locations, country) {
						continue
					}
					out.Postings = append(out.Postings, scanPosting{b.id, company, p.Title, p.URL, p.LocationsRaw, append([]string{}, p.Locations...), p.Remote, p.Published})
				}
			}
			if err := a.print(out, func(w io.Writer) error { return writeScan(w, out) }); err != nil {
				return err
			}
			if len(out.Failed) > 0 {
				return silentError{}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&country, "country", "", "only postings open to this country (two letters, or EU, EMEA, AMER, GLOBAL; postings in a region that holds the country and unknown places are kept)")
	cmd.Flags().StringArrayVar(&only, "board", nil, "scan only this board id, such as ashby:elmwood (repeatable)")
	return cmd
}

func writeScan(w io.Writer, out scanOutput) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "BOARD\tTITLE\tLOCATION\tREMOTE\tPUBLISHED\tURL")
	for _, p := range out.Postings {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", p.Board, p.Title, p.Location, p.Remote, p.Published, p.URL)
	}
	for _, f := range out.Failed {
		_, _ = fmt.Fprintf(tw, "%s\tfailed: %s\n", f.Board, f.Error)
	}
	_, _ = fmt.Fprintf(tw, "%d new postings on %d boards, %d failed\n", len(out.Postings), out.Boards, len(out.Failed))
	return tw.Flush()
}
