package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

// The lock screen names who asks, where and what kind of answer is expected.
// The question itself may hold code or data and is a choice of each device.

const (
	pushAgentsRoute  = "/agents"
	pushQuestionSize = 160
)

type pushTexts struct{ question, approval, mission, missionTitle, many, finished, failed string }

var pushTextsByLanguage = map[string]pushTexts{
	"pt-BR": {"Fez uma pergunta", "Pede aprovação", "Uma missão precisa de você", "Missão", "avisos esperam você", "Terminou a atividade", "Parou com erro"},
	"en":    {"Asked a question", "Asks for approval", "A mission needs you", "Mission", "notices are waiting for you", "Finished its work", "Stopped with an error"},
	"es":    {"Hizo una pregunta", "Pide aprobación", "Una misión te necesita", "Misión", "avisos te esperan", "Terminó la actividad", "Se detuvo con un error"},
}

func pushLanguage(language string) string {
	if _, known := pushTextsByLanguage[language]; known {
		return language
	}
	return "pt-BR"
}

// Only screens a notification can lead to. A device may ask the computer to
// open one of them after connecting, so this is a boundary, not a format.
var pushRoute = regexp.MustCompile(`^/(?:agents|p/[A-Za-z0-9_.~%-]{1,200}/terminals/[A-Za-z0-9_-]{1,100})$`)

func validPushRoute(route string) bool {
	return pushRoute.MatchString(route) && !strings.Contains(route, "..")
}

func runtimeRoute(projectID, runtimeID string) string {
	route := "/p/" + url.PathEscape(projectID) + "/terminals/" + url.PathEscape(runtimeID)
	if projectID == "" || !validPushRoute(route) {
		return pushAgentsRoute
	}
	return route
}

func cleanPushText(text string, limit int) string {
	text = strings.Map(func(r rune) rune {
		if r == utf8.RuneError || unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) > limit {
		text = string([]rune(text)[:limit-1]) + "…"
	}
	return text
}

func joinPushText(parts ...string) string {
	kept := parts[:0:0]
	for _, part := range parts {
		if part != "" {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, " · ")
}

// attentionPushPayload builds what one device shows for one pending request.
// The tag identifies the request, so announcing it again replaces the first
// notification; the group lets a newer request of the same agent retire it.
func attentionPushPayload(item attentionSnapshot, sub PushSubscription) []byte {
	texts := pushTextsByLanguage[pushLanguage(sub.Language)]
	title, body, route := cleanPushText(item.agent, 80), texts.question, pushAgentsRoute
	switch {
	case item.runtimeID == "":
		title, body, route = texts.missionTitle, texts.mission, "/"
	case item.finished == nexus.FinishReasonError:
		body = texts.failed
	case item.finished != "":
		body = texts.finished
	case item.approval:
		body = texts.approval
	}
	if item.runtimeID != "" {
		route = runtimeRoute(item.projectID, item.runtimeID)
	}
	if question := cleanPushText(item.summary, pushQuestionSize); sub.IncludeQuestion && question != "" {
		body = question
	}
	payload := encodePushPayload(title, joinPushText(cleanPushText(item.project, 60), body), route,
		"nexus-"+shortPushKey(attentionKey(item)), firstNonEmpty(item.runtimeID, item.missionID))
	return withAnswer(payload, item, sub)
}

func shortPushKey(value string) string {
	key := sha256.Sum256([]byte(value))
	return hex.EncodeToString(key[:8])
}

func attentionSummaryPayload(count int, sub PushSubscription) []byte {
	texts := pushTextsByLanguage[pushLanguage(sub.Language)]
	return encodePushPayload("Nexus", strconv.Itoa(count)+" "+texts.many, pushAgentsRoute, "nexus-many", "")
}

func encodePushPayload(title, body, route, tag, group string) []byte {
	payload, err := json.Marshal(map[string]string{
		"title": title, "body": body, "url": route, "tag": tag, "group": group,
	})
	if err != nil {
		return nil
	}
	return payload
}

// withWaiting adds the number for the app icon. Notices without it, such as a
// test, leave the number as it is.
func withWaiting(payload []byte, waiting int) []byte {
	var fields map[string]any
	if payload == nil || json.Unmarshal(payload, &fields) != nil {
		return payload
	}
	fields["waiting"] = waiting
	counted, err := json.Marshal(fields)
	if err != nil {
		return payload
	}
	return counted
}
