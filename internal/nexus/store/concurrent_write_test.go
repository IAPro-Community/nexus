package store

import (
	"path/filepath"
	"sync"
	"testing"
)

// The web server and the terminal processes open the same database. A write
// that started by reading must wait its turn, not fail at once.
func TestTwoProcessesSaveLayoutsWithoutBusyErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nexus.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = first.db.Close() })
	project, err := first.CreateProject(Project{Name: "Layouts", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = second.db.Close() })

	var wg sync.WaitGroup
	failures := make(chan error, 400)
	for _, st := range []*Store{first, second} {
		wg.Add(1)
		go func(st *Store) {
			defer wg.Done()
			for range 200 {
				if _, err := st.SaveLayoutWithRevision(project.ID, `{"tabs":[]}`, 0); err != nil {
					failures <- err
				}
			}
		}(st)
	}
	wg.Wait()
	close(failures)
	if count := len(failures); count > 0 {
		t.Fatalf("%d of 400 saves failed, first: %v", count, <-failures)
	}
}
