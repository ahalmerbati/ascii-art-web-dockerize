package handlers

import (
	"ascii-art-web-dockerize/ascii_art"
	"fmt"
	"log"
	"net/http"
	"strings"
	"text/template"
)

func HomeHandler(w http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/" {
		HandleError(w, http.StatusNotFound)
		return
	}

	if request.Method != http.MethodGet {
		HandleError(w, http.StatusMethodNotAllowed)
		return
	}
	renderTemplate(w, "index.html", nil)
}

func AsciiArtHandler(w http.ResponseWriter, request *http.Request) {
	// If the request method is not POST then it will redirect the user back to the home page (HTTP status code 303)
	if request.Method != http.MethodPost {
		HandleError(w, http.StatusMethodNotAllowed)
		return
	}

	err := request.ParseForm()
	// If the ParseForm() resulted in an error like a network issue the server cannot process the request. (HTTP status code 400)
	if err != nil {
		HandleError(w, http.StatusBadRequest)
		return
	}

	text := request.FormValue("text-input")
	font := request.FormValue("font-choice")

	asciiArt, err := ascii_art.ProcessAscii(text, font)

	if err != nil {
		errorMessage := err.Error()

		if strings.Contains(errorMessage, "maximum limit of 100 characters") || strings.Contains(errorMessage, "invalid character") {
			HandleError(w, http.StatusBadRequest)
			return
		}

		log.Printf("Internal error processing ASCII art. (Font: %s): %v", font, err)
		HandleError(w, http.StatusInternalServerError)
		return
	}

	templateData := ArtData {
		Text:  text,
		Font:  font,
		ASCII: asciiArt,
	}

	renderTemplate(w, "asciiart.html", templateData)
}

func SaveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		HandleError(w, http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		HandleError(w, http.StatusBadRequest)
		return
	}

	font := r.FormValue("font-choice")
	ascii := r.FormValue("ascii-art")

	fileContent := []byte(ascii)
	contentLength := len(fileContent)

	filename := fmt.Sprintf("ascii_art_output_%s.txt", font)

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", contentLength))
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	
	_, writeErr := w.Write(fileContent)
	if writeErr != nil {
		log.Printf("Error writing file content: %v", writeErr)
		HandleError(w, http.StatusInternalServerError)
		return
	}
}

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	t, err := template.ParseFiles("templates/" + tmpl)
	if err != nil {
		log.Printf("Error parsing template %s: %v", tmpl, err)
		// This is when a generic error occured on the server during the execution of the request. (HTTP status code 500)
		HandleError(w, http.StatusInternalServerError)
		return
	}
	t.Execute(w, data)
}

func HandleError(w http.ResponseWriter, code int) {
	statusText := http.StatusText(code)
	w.WriteHeader(code)

	data := ErrorData{
		StatusCode: code,
		StatusText: statusText,
	}

	templatePath := fmt.Sprintf("templates/errors/%d.html", code)
	t, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Printf("Error parsing error template %s: %v", templatePath, err)
		http.Error(w, fmt.Sprintf("%d %s", code, statusText), code)
		return
	}

	if err := t.Execute(w, data); err != nil {
		log.Printf("Error executing error template %s: %v", templatePath, err)
		http.Error(w, fmt.Sprintf("%d %s", code, statusText), code)
	}
}
