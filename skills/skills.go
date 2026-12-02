// Package skills embeds the agent skills shipped with clanker.
package skills

import (
	"embed"
	"io/fs"
)

// Name is the skill folder name and the name in its frontmatter.
const Name = "job-apply"

//go:embed job-apply
var embedded embed.FS

// FS holds the files of the job-apply skill, rooted at its folder.
var FS = func() fs.FS {
	sub, err := fs.Sub(embedded, Name)
	if err != nil {
		panic(err)
	}
	return sub
}()
