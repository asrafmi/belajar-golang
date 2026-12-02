package golang_web

import (
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func HTMLTemplateData(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.ParseFiles("./templates/name.gohtml"))

	template.ExecuteTemplate(w, "name.gohtml", map[string]interface{}{
		"Title": "Greeting",
		"Name":  "Jokowi!",
	})
}

func TestHTMLTemplateData(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	HTMLTemplateData(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	assert.Equal(t, "<!DOCTYPE html><html lang='en'><head><meta charset='UTF-8'><meta name='viewport' content='width=device-width, initial-scale=1.0'><title>Greeting</title></head><body><h1>Hello Jokowi!</h1></body></html>", string(body), "template is not equal")

}

type Page struct {
	Title  string
	Name   string
	Adress Adress
}

type Adress struct {
	Street string
	City   string
}

func HTMLTemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.ParseFiles("./templates/name.gohtml"))

	template.ExecuteTemplate(w, "name.gohtml", Page{
		Title: "Greeting",
		Name:  "Jokowi!",
		Adress: Adress{
			Street: "Jl ratapan",
		},
	})
}

func TestHTMLTemplateDataStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	HTMLTemplateDataStruct(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	assert.Equal(t, "<!DOCTYPE html><html lang='en'><head><meta charset='UTF-8'><meta name='viewport' content='width=device-width, initial-scale=1.0'><title>Greeting</title></head><body><h1>Hello Jokowi!</h1><h2>Jl ratapan</h2></body></html>", string(body), "template is not equal")

}
