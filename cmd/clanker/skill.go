package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"

	assets "github.com/cdimonaco/job-apply-clanker"
	"github.com/cdimonaco/job-apply-clanker/internal/skill"
)

// agentSkillDirs maps each supported agent to its user skills folder under $HOME.
var agentSkillDirs = map[string]string{
	"claude": filepath.Join(".claude", "skills"),
	"codex":  filepath.Join(".agents", "skills"),
}

// claudeAgentsDir is where Claude Code looks for subagents, under $HOME.
var claudeAgentsDir = filepath.Join(".claude", "agents")

func newSkillCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Install the job-apply and job-search skills and the job-scout agent",
		RunE: func(cmd *cobra.Command, argv []string) error {
			if len(argv) > 0 {
				return usageError{fmt.Errorf("unknown command %q for \"clanker skill\"", argv[0])}
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(newSkillInstallCmd(a))
	return cmd
}

// installTarget is one thing "skill install" writes: a skill folder, or the agent folder.
type installTarget struct {
	name, kind string
	src        fs.FS
	dir        string
}

type installedItem struct {
	Name string `json:"name"`
	skill.Result
	kind string
}

type installOutput struct {
	Installed []installedItem `json:"installed"`
	Edited    []string        `json:"edited"`
}

func newSkillInstallCmd(a *app) *cobra.Command {
	var (
		agent string
		dir   string
		force bool
	)
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Write the skills, and for Claude Code the agent, where the agent looks for them",
		Long: "Writes the job-apply and job-search skills in the skills folder of the agent. For Claude Code it also writes " +
			"the job-scout agent in ~/.claude/agents, unless --dir is given. A skill that was edited is reported and skipped, " +
			"the others are still installed, and the exit code is 1.",
		Args: args(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("dir") && strings.TrimSpace(dir) == "" {
				return usageError{errors.New("--dir is empty")}
			}
			targets, err := a.installTargets(agent, dir)
			if err != nil {
				return err
			}
			bi, _ := debug.ReadBuildInfo()
			ver := resolveVersion(version, commit, date, bi).Version
			out := installOutput{Installed: []installedItem{}, Edited: []string{}}
			var edited []error
			for _, t := range targets {
				res, err := skill.Install(t.src, t.dir, ver, force)
				var ee skill.EditedError
				switch {
				case errors.As(err, &ee):
					out.Edited = append(out.Edited, t.dir)
					edited = append(edited, fmt.Errorf("the %s %s in %s was edited or was not installed by clanker; --force overwrites it", t.name, t.kind, t.dir))
				case err != nil:
					return err
				default:
					out.Installed = append(out.Installed, installedItem{t.name, res, t.kind})
				}
			}
			err = a.print(out, func(w io.Writer) error {
				for _, it := range out.Installed {
					var err error
					switch it.Action {
					case skill.ActionUpToDate:
						_, err = fmt.Fprintf(w, "the %s %s in %s is up to date\n", it.Name, it.kind, it.Path)
					default:
						_, err = fmt.Fprintf(w, "%s the %s %s in %s\n", it.Action, it.Name, it.kind, it.Path)
					}
					if err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				return err
			}
			return errors.Join(edited...)
		},
	}
	cmd.Flags().StringVar(&agent, "agent", "claude", "agent whose user skills folder is used (claude or codex)")
	cmd.Flags().StringVar(&dir, "dir", "", "skills folder to use instead of the agent's; each skill goes in <dir>/<name>, and the job-scout agent is not installed")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite skills that were edited")
	return cmd
}

func (a *app) installTargets(agent, dir string) ([]installTarget, error) {
	rel, ok := agentSkillDirs[agent]
	if !ok {
		return nil, usageError{fmt.Errorf("unknown agent %q (want claude or codex)", agent)}
	}
	home := ""
	if dir == "" {
		if home = a.getenv("HOME"); home == "" {
			return nil, errors.New("cannot determine the home folder: HOME is not set; use --dir")
		}
		dir = filepath.Join(home, rel)
	} else {
		var err error
		if dir, err = filepath.Abs(dir); err != nil {
			return nil, err
		}
	}
	var targets []installTarget
	for _, name := range assets.Skills {
		src, err := fs.Sub(assets.Assets, "skills/"+name)
		if err != nil {
			return nil, err
		}
		targets = append(targets, installTarget{name, "skill", src, filepath.Join(dir, name)})
	}
	if agent == "claude" && home != "" {
		src, err := fs.Sub(assets.Assets, "agents")
		if err != nil {
			return nil, err
		}
		targets = append(targets, installTarget{strings.TrimSuffix(assets.Agent, ".md"), "agent", src, filepath.Join(home, claudeAgentsDir)})
	}
	return targets, nil
}
