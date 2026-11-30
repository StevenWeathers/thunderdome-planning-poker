package http

import (
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/text/language"
)

// imageNotices say that an image can't be shown for want of project access, in the languages of the UI
var imageNotices = []struct {
	tag   language.Tag
	lines [2]string
}{
	// the first is used when none of the browser's languages is one of these
	{language.English, [2]string{"Image hidden", "You don't have access to this project's images"}},
	{language.German, [2]string{"Bild ausgeblendet", "Kein Zugriff auf die Bilder dieses Projekts"}},
	{language.Spanish, [2]string{"Imagen oculta", "No tienes acceso a las imágenes de este proyecto"}},
	{language.Persian, [2]string{"تصویر پنهان است", "شما به تصاویر این پروژه دسترسی ندارید"}},
	{language.French, [2]string{"Image masquée", "Vous n'avez pas accès aux images de ce projet"}},
	{language.Italian, [2]string{"Immagine nascosta", "Non hai accesso alle immagini di questo progetto"}},
	{language.Portuguese, [2]string{"Imagem oculta", "Você não tem acesso às imagens deste projeto"}},
	{language.Russian, [2]string{"Изображение скрыто", "У вас нет доступа к изображениям этого проекта"}},
}

var imageNoticeLanguages = func() language.Matcher {
	tags := make([]language.Tag, 0, len(imageNotices))
	for _, notice := range imageNotices {
		tags = append(tags, notice.tag)
	}

	return language.NewMatcher(tags)
}()

// imageNotice is a picture of the notice in the closest of the accepted languages
func imageNotice(acceptLanguage string) []byte {
	// an unreadable header leaves no preferences, which matches the first
	preferred, _, _ := language.ParseAcceptLanguage(acceptLanguage)
	_, index, _ := imageNoticeLanguages.Match(preferred...)
	notice := imageNotices[index]
	direction := "ltr"
	if notice.tag == language.Persian {
		direction = "rtl"
	}

	// the apostrophes and letters of the notices need no escaping as element text
	return fmt.Appendf(nil,
		`<svg xmlns="http://www.w3.org/2000/svg" width="440" height="160" viewBox="0 0 440 160" direction="%s">`+
			`<rect x="1" y="1" width="438" height="158" rx="8" fill="#f3f4f6" stroke="#9ca3af" stroke-dasharray="6 4"/>`+
			`<g fill="none" stroke="#6b7280" stroke-width="3" stroke-linecap="round">`+
			`<rect x="202" y="40" width="36" height="28" rx="4"/><path d="M210 40v-7a10 10 0 0 1 20 0v7"/></g>`+
			`<g font-family="system-ui, sans-serif" text-anchor="middle" fill="#374151">`+
			`<text x="220" y="100" font-size="17" font-weight="600">%s</text>`+
			`<text x="220" y="126" font-size="14">%s</text></g></svg>`,
		direction, notice.lines[0], notice.lines[1])
}

// noticeWriter swaps a refusal for the picture saying why
type noticeWriter struct {
	http.ResponseWriter
	acceptLanguage string
	refused        bool
}

func (w *noticeWriter) WriteHeader(status int) {
	if status != http.StatusForbidden {
		w.ResponseWriter.WriteHeader(status)
		return
	}

	w.refused = true
	body := imageNotice(w.acceptLanguage)
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	// it must not outlast the lack of access
	w.Header().Set("Cache-Control", "no-store")
	w.ResponseWriter.WriteHeader(status)
	_, _ = w.ResponseWriter.Write(body)
}

func (w *noticeWriter) Write(data []byte) (int, error) {
	if w.refused {
		return len(data), nil
	}

	return w.ResponseWriter.Write(data)
}

// Unwrap lets a response controller reach the connection
func (w *noticeWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// withImageNotice shows those refused an image a picture saying so, as an image of a story can reach people outside
// its project. Requests that don't ask for images get the usual response.
func withImageNotice(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("Accept"), "image/") {
			w = &noticeWriter{ResponseWriter: w, acceptLanguage: r.Header.Get("Accept-Language")}
		}

		h(w, r)
	}
}
