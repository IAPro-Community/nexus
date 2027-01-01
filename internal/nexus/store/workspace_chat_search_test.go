package store

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchWorkspaceChatSessionsLooksInsideMessages(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	project, err := st.CreateProject(Project{Name: "Busca", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	say := func(title, content string) string {
		session, err := st.CreateWorkspaceChatSession(WorkspaceChatSession{ProjectID: project.ID, Title: title})
		if err != nil {
			t.Fatal(err)
		}
		if content != "" {
			if _, err := st.AppendWorkspaceChatTurn(WorkspaceChatTurn{SessionID: session.ID, Role: "ASSISTANT", Content: content}); err != nil {
				t.Fatal(err)
			}
		}
		return session.ID
	}
	inside := say("Primeira", strings.Repeat("antes ", 40)+"o certificado venceu ontem "+strings.Repeat("depois ", 40))
	titled := say("Certificado do site", "")
	say("Outra", "nada a ver")
	literal := say("Porcentagem", "usa 100% da cota")

	found, err := st.SearchWorkspaceChatSessions(project.ID, "CERTIFICADO", 50)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]WorkspaceChatMatch{}
	for _, match := range found {
		byID[match.ID] = match
	}
	if len(found) != 2 || byID[titled].Snippet != "" {
		t.Fatalf("found = %+v", found)
	}
	snippet := byID[inside].Snippet
	if !strings.Contains(snippet, "certificado venceu") || len([]rune(snippet)) > chatSnippetRunes+2 {
		t.Fatalf("snippet = %q", snippet)
	}
	// Accented capitals are letters too.
	accented := say("Índice quebrado", "")
	shouted := say("Outro assunto", "A AÇÃO falhou")
	for words, want := range map[string]string{"índice": accented, "ação": shouted} {
		found, err = st.SearchWorkspaceChatSessions(project.ID, words, 50)
		if err != nil || len(found) != 1 || found[0].ID != want {
			t.Fatalf("search %q = %+v %v", words, found, err)
		}
	}
	// The passage reads as text: the marks of the formatting stay out.
	say("Formatada", "```sh\nmake publicar\n``` e **pronto** com `tag`")
	found, err = st.SearchWorkspaceChatSessions(project.ID, "publicar", 50)
	if err != nil || len(found) != 1 || found[0].Snippet != "sh make publicar e pronto com tag" {
		t.Fatalf("formatted passage = %+v %v", found, err)
	}
	// The words of the search are words, not a pattern.
	found, err = st.SearchWorkspaceChatSessions(project.ID, "100%", 50)
	if err != nil || len(found) != 1 || found[0].ID != literal {
		t.Fatalf("literal search = %+v %v", found, err)
	}
	if found, _ := st.SearchWorkspaceChatSessions(project.ID, "_", 50); len(found) != 0 {
		t.Fatalf("underscore matched anything: %+v", found)
	}
	if found, _ := st.SearchWorkspaceChatSessions("other", "certificado", 50); len(found) != 0 {
		t.Fatalf("crossed projects: %+v", found)
	}
}
