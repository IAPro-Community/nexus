package web

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func newChatThread(t *testing.T, client *http.Client, base, csrf, projectID, title string) store.WorkspaceChatSession {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"title": title})
	request, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+projectID+"/workspace-chat/sessions", bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var session store.WorkspaceChatSession
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil || session.ID == "" {
		t.Fatalf("create thread: %v (%d)", err, response.StatusCode)
	}
	return session
}

func uploadChatFile(t *testing.T, client *http.Client, url, csrf, name string, content []byte) (int, chatAttachmentUpload) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("file", name)
	_, _ = part.Write(content)
	_ = form.Close()
	request, _ := http.NewRequest(http.MethodPost, url, &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var saved chatAttachmentUpload
	_ = json.NewDecoder(response.Body).Decode(&saved)
	return response.StatusCode, saved
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// A file reaches the conversation, comes back byte for byte, travels with the
// message that carried it and leaves the disk with the conversation.
func TestWorkspaceChatAttachmentsPersistWithTheTurnAndLeaveWithTheThread(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	session := newChatThread(t, client, base, csrf, project.ID, "Com anexos")
	threadURL := base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID

	wav := append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 32)...)
	files := []struct {
		name, kind string
		content    []byte
	}{
		{"tela.png", "image", pngBytes(t)},
		{"notas.md", "text", []byte("# Notas\nlinha")},
		{"contrato.pdf", "document", []byte("%PDF-1.7\n...")},
		{"recado.wav", "audio", wav},
	}
	var ids []string
	for _, file := range files {
		status, saved := uploadChatFile(t, client, threadURL+"/attachments", csrf, file.name, file.content)
		if status != http.StatusCreated || saved.Kind != file.kind || saved.Name != file.name {
			t.Fatalf("%s: status=%d saved=%+v", file.name, status, saved)
		}
		if saved.Transcript != "" {
			t.Fatalf("%s: a transcript nobody made: %q", file.name, saved.Transcript)
		}
		response, err := client.Get(threadURL + "/attachments/" + saved.ID)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(response.Body)
		response.Body.Close()
		if file.kind != "image" && !bytes.Equal(got, file.content) {
			t.Fatalf("%s came back changed", file.name)
		}
		if response.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s served without nosniff", file.name)
		}
		ids = append(ids, saved.ID)
	}

	body, _ := json.Marshal(map[string]any{"content": "Veja os arquivos", "idempotency_key": "k1", "attachment_ids": ids})
	request, _ := http.NewRequest(http.MethodPost, threadURL+"/run", bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("run status=%d", response.StatusCode)
	}
	turns := fetchTurns(t, client, threadURL+"/turns")
	if len(turns) == 0 || turns[0].Role != store.WorkspaceChatUser {
		t.Fatalf("user turn missing: %+v", turns)
	}
	for _, id := range ids {
		if !strings.Contains(turns[0].PayloadJSON, id) {
			t.Fatalf("turn lost attachment %s: %s", id, turns[0].PayloadJSON)
		}
	}

	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	history := workspaceChatHistory(st, session.ID, "another-turn")
	if len(history) == 0 || !strings.Contains(history[0].Text, "tela.png") {
		t.Fatalf("a later message does not know the files: %+v", history)
	}

	dir, err := chatAttachmentsDir(session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != len(files) {
		t.Fatalf("files on disk: %d, %v", len(entries), err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		if active, err := st.ActiveWorkspaceChatRun(session.ID); err == nil && active == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("run never ended")
		}
		time.Sleep(20 * time.Millisecond)
	}
	request, _ = http.NewRequest(http.MethodDelete, threadURL, nil)
	request.Header.Set("X-CSRF-Token", csrf)
	if response, err = client.Do(request); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("files outlived the conversation: %v", err)
	}
}

// What cannot be sent is refused before anything runs.
func TestWorkspaceChatRefusesForeignMissingAndUnsafeFiles(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	own := newChatThread(t, client, base, csrf, project.ID, "Minha")
	other := newChatThread(t, client, base, csrf, project.ID, "Outra")
	urlOf := func(id string) string {
		return base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + id
	}
	for name, content := range map[string][]byte{
		"programa.exe": {0x4d, 0x5a, 0x90, 0x00},
		"falso.png":    []byte("<script>alert(1)</script>"),
		"binario.txt":  {0x00, 0x01, 0x02},
	} {
		if status, _ := uploadChatFile(t, client, urlOf(own.ID)+"/attachments", csrf, name, content); status != http.StatusBadRequest {
			t.Fatalf("%s status=%d, want 400", name, status)
		}
	}
	big := append([]byte("%PDF-"), make([]byte, attachmentMaxFileBytes+1)...)
	if status, _ := uploadChatFile(t, client, urlOf(own.ID)+"/attachments", csrf, "grande.pdf", big); status != http.StatusRequestEntityTooLarge {
		t.Fatalf("large file status=%d", status)
	}
	_, foreign := uploadChatFile(t, client, urlOf(other.ID)+"/attachments", csrf, "a.txt", []byte("de outra conversa"))
	_, gone := uploadChatFile(t, client, urlOf(own.ID)+"/attachments", csrf, "b.txt", []byte("some do disco"))
	dir, _ := chatAttachmentsDir(own.ID)
	if err := os.Remove(filepath.Join(dir, gone.ID+".txt")); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{foreign.ID, gone.ID, "att_inexistente"} {
		body, _ := json.Marshal(map[string]any{"content": "oi", "attachment_ids": []string{id}})
		request, _ := http.NewRequest(http.MethodPost, urlOf(own.ID)+"/run", bytes.NewReader(body))
		request.Header.Set("X-CSRF-Token", csrf)
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("attachment %s status=%d, want 400", id, response.StatusCode)
		}
	}
	if turns := fetchTurns(t, client, urlOf(own.ID)+"/turns"); len(turns) != 0 {
		t.Fatalf("a refused message was stored: %+v", turns)
	}
	response, err := client.Get(urlOf(own.ID) + "/attachments/" + foreign.ID)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("foreign attachment status=%d", response.StatusCode)
	}
}

func TestSearchDirectoryNamesAgentsAndConversationsOfEveryProject(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	session := newChatThread(t, client, srv.URL(), csrf, project.ID, "Erro 502 no gateway")
	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Emissor de notas"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Delegate", IdentityKind: "EPHEMERAL_WORKER"}); err != nil {
		t.Fatal(err)
	}
	response, err := client.Get(srv.URL() + "/api/v1/search/directory")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var got struct {
		Agents        []store.AgentDirectoryEntry        `json:"agents"`
		Conversations []store.ConversationDirectoryEntry `json:"conversations"`
	}
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Agents) != 1 || got.Agents[0].ID != agent.ID || got.Agents[0].ProjectName != project.Name {
		t.Fatalf("agents = %+v", got.Agents)
	}
	if len(got.Conversations) != 1 || got.Conversations[0].ID != session.ID || got.Conversations[0].Title != "Erro 502 no gateway" {
		t.Fatalf("conversations = %+v", got.Conversations)
	}
}

func TestRemovedChatFileLeavesOnlyWhileNoMessageCarriesIt(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	thread := newChatThread(t, client, srv.URL(), csrf, project.ID, "Arquivos")
	url := srv.URL() + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + thread.ID
	_, unsent := uploadChatFile(t, client, url+"/attachments", csrf, "a.txt", []byte("desisti"))
	_, sent := uploadChatFile(t, client, url+"/attachments", csrf, "b.txt", []byte("enviado"))
	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: thread.ID, Role: "user", Content: "veja",
		PayloadJSON: mustJSON(map[string]any{"attachments": []any{map[string]any{"id": sent.ID}}}),
	}); err != nil {
		t.Fatal(err)
	}
	dir, _ := chatAttachmentsDir(thread.ID)
	for _, step := range []struct {
		id   string
		want int
	}{{unsent.ID, http.StatusNoContent}, {unsent.ID, http.StatusNotFound}, {sent.ID, http.StatusConflict}} {
		request, _ := http.NewRequest(http.MethodDelete, url+"/attachments/"+step.id, nil)
		request.Header.Set("X-CSRF-Token", csrf)
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != step.want {
			t.Fatalf("delete %s status=%d, want %d", step.id, response.StatusCode, step.want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, unsent.ID+".txt")); !os.IsNotExist(err) {
		t.Fatal("the removed file is still on disk")
	}
	if _, err := os.Stat(filepath.Join(dir, sent.ID+".txt")); err != nil {
		t.Fatal("the file of a sent message was lost")
	}
}
