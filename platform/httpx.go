package platform

import (
	"encoding/json"
	"net/http"
	"strconv"
)

const maxBody = 1 << 20

// WriteJSON schrijft v als JSON met de gegeven status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError schrijft {"error": msg} (al uitgeschreven tekst, niet vertaald).
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, ErrorBody{Error: msg})
}

// WriteLocalizedError schrijft {"error": <tekst>, "code": code, "fields": fields}
// in de taal van de Accept-Language-header van r. fields mag nil zijn.
func WriteLocalizedError(w http.ResponseWriter, r *http.Request, status int, code string, fields map[string]string) {
	lang := NegotiateLang(r.Header.Get("Accept-Language"))
	WriteJSON(w, status, ErrorBody{Error: Translate(lang, code), Code: code, Fields: fields})
}

// NotFound is de vangnet-handler: 404 in de taal van de aanvraag.
func NotFound(w http.ResponseWriter, r *http.Request) {
	WriteLocalizedError(w, r, http.StatusNotFound, CodeNotFound, nil)
}

// PathInt64 leest een positief geheel getal uit r.PathValue(name).
func PathInt64(r *http.Request, name string) (int64, bool) {
	n, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// ReadJSON leest de body in dst; bij fout is 400/413 al beantwoord en geeft false.
func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		if _, tooBig := err.(*http.MaxBytesError); tooBig {
			WriteLocalizedError(w, r, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, nil)
		} else {
			WriteLocalizedError(w, r, http.StatusBadRequest, CodeInvalidJSON, nil)
		}
		return false
	}
	return true
}
