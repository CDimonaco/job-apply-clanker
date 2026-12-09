package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBoardLinks(t *testing.T) {
	w := newWorkspace(t)
	if links, err := w.BoardLinks(); err != nil || links != nil {
		t.Fatalf("no file: %v %v", links, err)
	}
	file := "# boards\n\nhttps://jobs.lever.co/kestrel\n  https://jobs.ashbyhq.com/elmwood  \n# off\n"
	if err := os.WriteFile(filepath.Join(w.Dir, "boards.txt"), []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	links, err := w.BoardLinks()
	if err != nil || !slices.Equal(links, []string{"https://jobs.lever.co/kestrel", "https://jobs.ashbyhq.com/elmwood"}) {
		t.Fatalf("links %q %v", links, err)
	}
}

func TestAddBoardLink(t *testing.T) {
	w := newWorkspace(t)
	never := func(string) bool { return false }
	added, err := w.AddBoardLink("https://jobs.lever.co/kestrel", never)
	if err != nil || !added {
		t.Fatalf("first add: %v %v", added, err)
	}
	added, err = w.AddBoardLink("https://jobs.lever.co/Kestrel", func(e string) bool { return e == "https://jobs.lever.co/kestrel" })
	if err != nil || added {
		t.Fatalf("a board already there must not be added again: %v %v", added, err)
	}
	path := filepath.Join(w.Dir, "boards.txt")
	if err := os.WriteFile(path, []byte("# mine\nhttps://jobs.lever.co/kestrel"), 0o644); err != nil {
		t.Fatal(err)
	}
	if added, err = w.AddBoardLink("https://jobs.ashbyhq.com/elmwood", never); err != nil || !added {
		t.Fatalf("add: %v %v", added, err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "# mine\nhttps://jobs.lever.co/kestrel\nhttps://jobs.ashbyhq.com/elmwood\n" {
		t.Errorf("file %q", got)
	}
}
