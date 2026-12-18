package txn

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"mime/multipart"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// TestRequestOnlyFields_NotFromBody requires json:"-" and form:"-" on every Host and path-parameter field
func TestRequestOnlyFields_NotFromBody(t *testing.T) {

	fileSet := token.NewFileSet()
	filenames, err := filepath.Glob("*.go")

	if err != nil {
		t.Fatal(err)
	}

	checked := 0

	for _, filename := range filenames {

		if strings.HasSuffix(filename, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(fileSet, filename, nil, 0)

		if err != nil {
			t.Fatal(err)
		}

		ast.Inspect(file, func(node ast.Node) bool {

			field, ok := node.(*ast.Field)

			if !ok || field.Tag == nil {
				return true
			}

			// Read the field's struct tag
			raw, err := strconv.Unquote(field.Tag.Value)

			if err != nil {
				t.Fatal(err)
			}

			tag := reflect.StructTag(raw)

			// Skip fields that do come from the body
			if tag.Get("header") != "Host" && tag.Get("param") == "" {
				return true
			}

			checked++

			// RULE: The body binders must skip this field
			if tag.Get("json") != "-" || tag.Get("form") != "-" {
				t.Errorf("%s: a Host or path field needs json:\"-\" form:\"-\"", fileSet.Position(field.Pos()))
			}

			return true
		})
	}

	// A scan that matched nothing would pass without testing anything
	if checked == 0 {
		t.Fatal("found no Host or path fields to check")
	}
}

// TestRequestOnlyFields_JSONBodyIgnored confirms a JSON body naming Host or the path ID changes neither
func TestRequestOnlyFields_JSONBodyIgnored(t *testing.T) {

	input := GetAccount_Statuses{Host: "good.example", ID: "REAL"}

	if err := json.Unmarshal([]byte(`{"Host":"evil.example","host":"evil.example","ID":"OTHER","id":"OTHER"}`), &input); err != nil {
		t.Fatal(err)
	}

	if input.Host != "good.example" || input.ID != "REAL" {
		t.Errorf("the body must not change Host or ID, got Host=%q ID=%q", input.Host, input.ID)
	}
}

// TestUploadFields_NotFromJSON confirms no uploaded-file field can be read from a JSON body
func TestUploadFields_NotFromJSON(t *testing.T) {

	types := []any{PatchAccount_UpdateCredentials{}, PostMedia{}}
	checked := 0

	// RULE: Every uploaded-file field is hidden from the JSON binder
	for _, value := range types {

		valueType := reflect.TypeOf(value)

		for index := range valueType.NumField() {

			field := valueType.Field(index)

			if field.Type != reflect.TypeFor[*multipart.FileHeader]() {
				continue
			}

			checked++

			if field.Tag.Get("json") != "-" {
				t.Errorf("%s.%s: an uploaded file needs json:\"-\"", valueType.Name(), field.Name)
			}
		}
	}

	// A scan that matched nothing would pass without testing anything
	if checked == 0 {
		t.Fatal("found no uploaded-file fields to check")
	}

	// A JSON body naming the file leaves it empty
	var input PostMedia

	if err := json.Unmarshal([]byte(`{"file":{"Filename":"cat.png","Size":12345}}`), &input); err != nil {
		t.Fatal(err)
	}

	if input.File != nil {
		t.Errorf("a JSON body must not create an uploaded file, got %+v", input.File)
	}
}
