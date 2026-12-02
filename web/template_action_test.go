package golang_web

import (
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

type IfTemplateType struct {
	Title  string
	Name   string
	Adress Adress
}

func IfHTMLTemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.ParseFiles("./templates/if.gohtml"))

	template.ExecuteTemplate(w, "if.gohtml", IfTemplateType{
		Title: "Greeting",
		Name:  "Jokowi!",
	})
}

func TestIfHTMLTemplateDataStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	IfHTMLTemplateDataStruct(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	expected := "<!DOCTYPE html>\n" +
		"<html lang='en'>\n" +
		"<head>\n" +
		"    <meta charset='UTF-8'>\n" +
		"    <meta name='viewport' content='width=device-width, initial-scale=1.0'>\n" +
		"    <title>Greeting</title>\n" +
		"</head>\n" +
		"<body>\n" +
		"\n" +
		"    <h1>Hello Jokowi!</h1>\n" +
		"\n" +
		"</body>\n" +
		"</html>"
	assert.Equal(t, expected, string(body), "template is not equal")
}

func ElseHTMLTemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.ParseFiles("./templates/if.gohtml"))

	template.ExecuteTemplate(w, "if.gohtml", IfTemplateType{
		Title: "Greeting",
	})
}

func TestElseHTMLTemplateDataStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	ElseHTMLTemplateDataStruct(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	expected := "<!DOCTYPE html>\n" +
		"<html lang='en'>\n" +
		"<head>\n" +
		"    <meta charset='UTF-8'>\n" +
		"    <meta name='viewport' content='width=device-width, initial-scale=1.0'>\n" +
		"    <title>Greeting</title>\n" +
		"</head>\n" +
		"<body>\n" +
		"\n" +
		"    <h1>Hello</h1>\n" +
		"\n" +
		"</body>\n" +
		"</html>"
	assert.Equal(t, expected, string(body), "template is not equal")
}

func OperatorHTMLTemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.ParseFiles("./templates/operator.gohtml"))

	template.ExecuteTemplate(w, "operator.gohtml", map[string]interface{}{
		"Title":      "Operator",
		"FinalValue": 69,
	})
}

func TestOperatorHTMLTemplateDataStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	OperatorHTMLTemplateDataStruct(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	expected := "<!DOCTYPE html>\n" +
		"<html lang='en'>\n" +
		"<head>\n" +
		"    <meta charset='UTF-8'>\n" +
		"    <meta name='viewport' content='width=device-width, initial-scale=1.0'>\n" +
		"    <title>Operator</title>\n" +
		"</head>\n" +
		"<body>\n" +
		"\n" +
		"    <h1>Try Harder</h1>\n" +
		"\n" +
		"</body>\n" +
		"</html>"
	assert.Equal(t, expected, string(body), "template is not equal")
}

var rangeFuncMap = template.FuncMap{
	"add": func(a, b int) int { return a + b },
}

func RangeHTMLTemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.New("range.gohtml").Funcs(rangeFuncMap).ParseFiles("./templates/range.gohtml"))

	template.ExecuteTemplate(w, "range.gohtml", map[string]interface{}{
		"Title": "Range",
		"Hobbies": []string{
			"Futsal",
			"Sepak Bola",
			"Lari",
		},
	})
}

func TestRangeHTMLTemplateDataStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	RangeHTMLTemplateDataStruct(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	expected := "<!DOCTYPE html>\n" +
		"<html lang='en'>\n" +
		"<head>\n" +
		"    <meta charset='UTF-8'>\n" +
		"    <meta name='viewport' content='width=device-width, initial-scale=1.0'>\n" +
		"    <title>Range</title>\n" +
		"</head>\n" +
		"<body>\n" +
		"\n" +
		"    <h1>1: Futsal</h1>\n\n" +
		"    <h1>2: Sepak Bola</h1>\n\n" +
		"    <h1>3: Lari</h1>\n" +
		"\n" +
		"</body>\n" +
		"</html>"
	assert.Equal(t, expected, string(body), "template is not equal")
}

func EmptyRangeHTMLTemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.New("range.gohtml").Funcs(rangeFuncMap).ParseFiles("./templates/range.gohtml"))

	template.ExecuteTemplate(w, "range.gohtml", map[string]interface{}{
		"Title":   "Range",
		"Hobbies": []string{},
	})
}

func TestEmptyRangeHTMLTemplateDataStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	EmptyRangeHTMLTemplateDataStruct(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	expected := "<!DOCTYPE html>\n" +
		"<html lang='en'>\n" +
		"<head>\n" +
		"    <meta charset='UTF-8'>\n" +
		"    <meta name='viewport' content='width=device-width, initial-scale=1.0'>\n" +
		"    <title>Range</title>\n" +
		"</head>\n" +
		"<body>\n" +
		"\n" +
		"    <h1>Tidak ada data</h1>\n" +
		"\n" +
		"</body>\n" +
		"</html>"
	assert.Equal(t, expected, string(body), "template is not equal")
}

func AddressHTMLTemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.ParseFiles("./templates/address.gohtml"))

	template.ExecuteTemplate(w, "address.gohtml", map[string]interface{}{
		"Title": "Address",
		"Name":  "Jokowi",
		"Address": Adress{
			Street: "jl ratapan",
			City:   "Solo",
		},
	})
}

func TestAddressHTMLTemplateDataStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	AddressHTMLTemplateDataStruct(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	expected := "<!DOCTYPE html>\n" +
		"<html lang='en'>\n" +
		"<head>\n" +
		"    <meta charset='UTF-8'>\n" +
		"    <meta name='viewport' content='width=device-width, initial-scale=1.0'>\n" +
		"    <title>Address</title>\n" +
		"</head>\n" +
		"<body>\n" +
		"\n" +
		"    <h1>Jokowi</h1>\n" +
		"    \n" +
		"        <p>Street: jl ratapan</p>\n" +
		"        <p>City: Solo</p>\n" +
		"    \n" +
		"</body>\n" +
		"</html>"
	assert.Equal(t, expected, string(body), "template is not equal")
}

func EmptyAddressHTMLTemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	template := template.Must(template.ParseFiles("./templates/address.gohtml"))

	template.ExecuteTemplate(w, "address.gohtml", map[string]interface{}{
		"Title": "Address",
		"Name":  "Jokowi",
	})
}

func TestEmptyAddressHTMLTemplateDataStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	res := httptest.NewRecorder()

	EmptyAddressHTMLTemplateDataStruct(res, req)

	body, _ := io.ReadAll(res.Result().Body)
	expected := "<!DOCTYPE html>\n" +
		"<html lang='en'>\n" +
		"<head>\n" +
		"    <meta charset='UTF-8'>\n" +
		"    <meta name='viewport' content='width=device-width, initial-scale=1.0'>\n" +
		"    <title>Address</title>\n" +
		"</head>\n" +
		"<body>\n" +
		"\n" +
		"    <h1>Jokowi</h1>\n" +
		"    \n" +
		"        <p>No address available.</p>\n" +
		"    \n" +
		"</body>\n" +
		"</html>"
	assert.Equal(t, expected, string(body), "template is not equal")
}
