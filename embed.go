// Package clanker embeds the skills and the agent that "clanker skill install" writes.
// The repository is also a Claude Code plugin, so they stay where the plugin expects them.
package clanker

import "embed"

// Skills are the folder names under skills/, and the names in their frontmatter.
var Skills = []string{"job-apply", "job-search"}

// Agent is the file under agents/ that Claude Code loads as a subagent.
const Agent = "job-scout.md"

// Assets holds skills/<name>/ for every skill and agents/.
//
//go:embed skills agents
var Assets embed.FS
