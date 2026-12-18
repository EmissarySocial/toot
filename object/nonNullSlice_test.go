package object

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// TestNonNullSlice_MarshalsNilAsArray writes a nil slice as "[]", never "null"
func TestNonNullSlice_MarshalsNilAsArray(t *testing.T) {

	// Marshal an Account whose slices are all nil
	result, err := json.Marshal(Account{})

	if err != nil {
		t.Fatal(err)
	}

	// Each slice is still present, as an empty array
	for _, field := range []string{`"fields":[]`, `"emojis":[]`} {
		if !strings.Contains(string(result), field) {
			t.Errorf("an empty Account must carry %s", field)
		}
	}
}

// TestNonNullSlice_FieldsKeepTheGuarantee refuses a NonNullSlice field that is a pointer, or that is
// tagged omitempty or omitzero
func TestNonNullSlice_FieldsKeepTheGuarantee(t *testing.T) {

	// The encoder skips or nulls such a field before it ever calls MarshalJSON, so only the declaration can be checked
	files, err := filepath.Glob("*.go")

	if err != nil {
		t.Fatal(err)
	}

	for _, filename := range files {

		if strings.HasSuffix(filename, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(token.NewFileSet(), filename, nil, 0)

		if err != nil {
			t.Fatal(err)
		}

		ast.Inspect(file, func(node ast.Node) bool {

			// Skip everything but NonNullSlice fields
			field, isField := node.(*ast.Field)

			if !isField || !strings.Contains(typeText(field.Type), "NonNullSlice") {
				return true
			}

			// RULE: No pointers
			if _, isPointer := field.Type.(*ast.StarExpr); isPointer {
				t.Errorf("%s: a *NonNullSlice marshals a nil pointer as null", filename)
			}

			// RULE: No tag that drops an empty value
			if field.Tag != nil {
				tag, _ := strconv.Unquote(field.Tag.Value)

				if options := reflect.StructTag(tag).Get("json"); strings.Contains(options, "omitempty") || strings.Contains(options, "omitzero") {
					t.Errorf("%s: %q drops an empty NonNullSlice from the JSON", filename, options)
				}
			}

			return true
		})
	}
}

// typeText names the identifiers in a type expression, enough to spot NonNullSlice inside it
func typeText(expression ast.Expr) string {

	var names []string

	ast.Inspect(expression, func(node ast.Node) bool {
		if identifier, isIdentifier := node.(*ast.Ident); isIdentifier {
			names = append(names, identifier.Name)
		}
		return true
	})

	return strings.Join(names, " ")
}
