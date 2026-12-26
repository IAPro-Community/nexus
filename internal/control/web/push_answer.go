package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// Answering from the notice. The phone may be locked and in other hands, so a
// device must ask for it, and only a yes/no question that the notice shows in
// full gets buttons. The answer is bound to that exact question.

type pushAnswerTexts struct{ yes, no, changed, unsent string }

var pushAnswerTextsByLanguage = map[string]pushAnswerTexts{
	"pt-BR": {"Sim", "Não", "A pergunta mudou ou já foi respondida. Abra o Nexus para ver.", "Não deu para confirmar a resposta. Abra o Nexus para conferir."},
	"en":    {"Yes", "No", "The question changed or was already answered. Open Nexus to see it.", "The answer could not be confirmed. Open Nexus to check."},
	"es":    {"Sí", "No", "La pregunta cambió o ya fue respondida. Abre Nexus para verla.", "No se pudo confirmar la respuesta. Abre Nexus para comprobarlo."},
}

var (
	yesNoToken = regexp.MustCompile(`(?i)[\[(]?\b(?:y\s*/\s*n|yes\s*/\s*no)\b[\])]?`)
	// Questions that do not say what would be approved.
	vagueQuestion = regexp.MustCompile(`(?i)^(?:do you want to |would you like to |deseja |quer |¿?desea )?` +
		`(?:proceed|continue|confirm|are you sure|approve|allow|prosseguir|continuar|confirmar|tem certeza|aprovar|permitir|está seguro)` +
		`(?: anyway| mesmo assim)?$`)
)

// noticeAnswer identifies the question a notice may answer; nil when it must
// be answered in Nexus.
func noticeAnswer(sess registry.RuntimeSession) *registry.AttentionResponseExpectation {
	if sess.PromptKind != "yn" || !answerableQuestion(sess.AttentionContext) {
		return nil
	}
	expected := registry.AttentionResponseExpectation{
		Fingerprint: sess.AttentionFingerprint, Revision: sess.AttentionRevision,
		Generation:    fmt.Sprintf("%d:%d", sess.HostGeneration, sess.ProviderGeneration),
		InteractionID: sess.AttentionInteractionID,
	}
	if registry.ValidateAttentionResponse(sess, expected) != nil {
		return nil
	}
	return &expected
}

func answerableQuestion(text string) bool {
	full := cleanPushText(text, utf8.RuneCountInString(text)+1)
	if utf8.RuneCountInString(full) > pushQuestionSize || strings.HasSuffix(full, "…") || strings.HasSuffix(full, "...") {
		return false
	}
	// Something after [y/N] is a reply already typed; a terminal opened by an
	// older Nexus still reports it as a question.
	if at := yesNoToken.FindAllStringIndex(full, -1); len(at) > 0 && strings.Trim(full[at[len(at)-1][1]:], " ?:.>") != "" {
		return false
	}
	asked := strings.Trim(yesNoToken.ReplaceAllString(full, " "), " ?:.!>")
	return asked != "" && !vagueQuestion.MatchString(asked)
}

// answersFromNotice: the notice at the fixed address belongs to Connect, which
// has no session here to answer with.
func (sub PushSubscription) answersFromNotice() bool {
	return sub.AnswerFromNotice && sub.IncludeQuestion && !sub.FixedAddress
}

func withAnswer(payload []byte, item attentionSnapshot, sub PushSubscription) []byte {
	if item.answer == nil || item.finished != "" || !sub.answersFromNotice() {
		return payload
	}
	var fields map[string]any
	if payload == nil || json.Unmarshal(payload, &fields) != nil {
		return payload
	}
	texts := pushAnswerTextsByLanguage[pushLanguage(sub.Language)]
	fields["answer"] = map[string]any{
		"runtime_id": item.runtimeID, "guard": item.answer,
		"yes": texts.yes, "no": texts.no, "changed": texts.changed, "unsent": texts.unsent,
	}
	answerable, err := json.Marshal(fields)
	// A cut payload would be no notice at all.
	if err != nil || len(answerable) > pushRecordSize-256 {
		return payload
	}
	return answerable
}

// mayAnswer reports whether this very device still accepts answers from its
// notices: an old notice must not outlive the choice.
func (p *pushService) mayAnswer(endpoint string, sess *Session) bool {
	if !sess.CanControl() {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	sub, known := p.subs[pushSubscriptionID(strings.TrimSpace(endpoint))]
	if !known || !sub.answersFromNotice() {
		return false
	}
	if sess.Remote {
		return sub.DeviceID != "" && sub.DeviceID == sess.DeviceID
	}
	return !sub.remote()
}

// handlePushAnswer takes a yes or no tapped on a notice.
func (s *Server) handlePushAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	svc, err := s.pushService()
	if err != nil || s.runtimeAttention == nil || s.answerAttention == nil {
		writeError(w, http.StatusServiceUnavailable, "answering is unavailable")
		return
	}
	var payload struct {
		Endpoint  string                                `json:"endpoint"`
		RuntimeID string                                `json:"runtime_id"`
		Answer    string                                `json:"answer"`
		Guard     registry.AttentionResponseExpectation `json:"guard"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<14)).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid answer payload")
		return
	}
	input, known := map[string]string{"yes": "y", "no": "n"}[payload.Answer]
	if !known {
		writeError(w, http.StatusBadRequest, "answer must be yes or no")
		return
	}
	if !svc.mayAnswer(payload.Endpoint, s.auth.AuthenticateRequest(r)) {
		writeError(w, http.StatusForbidden, "this device does not answer from notices")
		return
	}
	pending, err := s.runtimeAttention(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "attention state unavailable")
		return
	}
	asked := false
	for _, sess := range pending {
		if sess.RuntimeID == payload.RuntimeID && runtimeNeedsUser(sess) {
			current := noticeAnswer(sess)
			asked = current != nil && *current == payload.Guard
		}
	}
	if !asked {
		writeError(w, http.StatusConflict, "the question changed or was already answered")
		return
	}
	switch err := s.answerAttention(r.Context(), payload.RuntimeID, payload.Guard, input); {
	case errors.Is(err, registry.ErrAttentionConflict):
		writeError(w, http.StatusConflict, "the question changed or was already answered")
	case errors.Is(err, nexus.ErrAttentionHostIncompatible):
		writeError(w, http.StatusUnprocessableEntity, "this terminal must be answered in Nexus")
	case err != nil:
		writeError(w, http.StatusBadGateway, "answer delivery uncertain")
	default:
		answer := map[string]any{"status": "submitted"}
		if left, ok := s.waitingForUser(r.Context()); ok {
			answer["waiting"] = countWaiting(left)
		}
		writeJSON(w, http.StatusAccepted, answer)
	}
}
