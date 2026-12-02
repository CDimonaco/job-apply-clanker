package main

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/skill"
	"github.com/cdimonaco/job-apply-clanker/skills"
)

// agentSkillDirs maps each supported agent to its user skills folder under $HOME.
var agentSkillDirs = map[string]string{
	"claude": filepath.Join(".claude", "skills"),
	"codex":  filepath.Join(".agents", "skills"),
}

func newSkillCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Install the job-apply skill for a coding agent",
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

func newSkillInstallCmd(a *app) *cobra.Command {
	var (
		agent string
		dir   string
		force bool
	)
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Write the job-apply skill where the agent looks for skills",
		Args:  args(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("dir") && strings.TrimSpace(dir) == "" {
				return usageError{errors.New("--dir is empty")}
			}
			target, err := a.skillTarget(agent, dir)
			if err != nil {
				return err
			}
			bi, _ := debug.ReadBuildInfo()
			res, err := skill.Install(skills.FS, target, resolveVersion(version, commit, date, bi).Version, force)
			if err != nil {
				return err
			}
			return a.print(res, func(w io.Writer) error {
				var err error
				switch res.Action {
				case skill.ActionUpToDate:
					_, err = fmt.Fprintf(w, "the %s skill in %s is up to date\n", skills.Name, res.Path)
				default:
					_, err = fmt.Fprintf(w, "%s the %s skill in %s\n", res.Action, skills.Name, res.Path)
				}
				return err
			})
		},
	}
	cmd.Flags().StringVar(&agent, "agent", "claude", "agent whose user skills folder is used (claude or codex)")
	cmd.Flags().StringVar(&dir, "dir", "", "skills folder to use instead of the agent's; the skill goes in <dir>/"+skills.Name)
	cmd.Flags().BoolVar(&force, "force", false, "overwrite a skill that was edited")
	return cmd
}

func (a *app) skillTarget(agent, dir string) (string, error) {
	rel, ok := agentSkillDirs[agent]
	if !ok {
		return "", usageError{fmt.Errorf("unknown agent %q (want claude or codex)", agent)}
	}
	if dir != "" {
		return filepath.Abs(filepath.Join(dir, skills.Name))
	}
	home := a.getenv("HOME")
	if home == "" {
		return "", errors.New("cannot determine the home folder: HOME is not set; use --dir")
	}
	return filepath.Join(home, rel, skills.Name), nil
}
