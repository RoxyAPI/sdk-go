package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func errSchema(extra map[string]any, required ...any) map[string]any {
	props := map[string]any{
		"error": map[string]any{"type": "string", "example": "x"},
		"code":  map[string]any{"type": "string", "enum": []any{"not_found"}},
	}
	for k, v := range extra {
		props[k] = v
	}
	return map[string]any{"type": "object", "required": required, "properties": props}
}

func specWith(schemas ...map[string]any) map[string]any {
	responses := map[string]any{}
	for i, s := range schemas {
		responses[string(rune('4'))+"0"+string(rune('0'+i))] = map[string]any{
			"content": map[string]any{"application/json": map[string]any{"schema": s}},
		}
	}
	return map[string]any{"paths": map[string]any{"/x": map[string]any{"get": map[string]any{"responses": responses}}}}
}

func TestErrorResponseIsUnionOfSpecSchemas(t *testing.T) {
	suggestions := map[string]any{"type": "array", "description": "closest endpoints", "items": map[string]any{"type": "string"}}
	spec := specWith(
		errSchema(map[string]any{"doc_url": map[string]any{"type": "string", "description": "fix link"}}, "error", "code", "doc_url"),
		errSchema(map[string]any{"suggestions": suggestions}, "error"),
	)
	normalizeErrors(spec)
	er := spec["components"].(map[string]any)["schemas"].(map[string]any)["ErrorResponse"].(map[string]any)
	props := er["properties"].(map[string]any)
	for _, name := range []string{"error", "code", "doc_url", "suggestions"} {
		if props[name] == nil {
			t.Errorf("ErrorResponse lacks %q", name)
		}
	}
	if d := props["suggestions"].(map[string]any)["description"]; d != "closest endpoints" {
		t.Errorf("suggestions description = %v", d)
	}
	if _, pinned := props["code"].(map[string]any)["enum"]; pinned {
		t.Error("a per-operation enum leaked into the shared schema")
	}
	if got := strings.Join(stringList(er["required"]), ","); got != "code,error" {
		t.Errorf("required = %q, want code,error (doc_url is not required everywhere)", got)
	}
}

func TestMergeSchemaFailsOnTypeConflict(t *testing.T) {
	a := errSchema(map[string]any{"extra": map[string]any{"type": "string"}})
	b := errSchema(map[string]any{"extra": map[string]any{"type": "integer"}})
	merged, err := mergeSchema(nil, a, nil, "a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mergeSchema(merged, b, nil, "b"); err == nil || !strings.Contains(err.Error(), "extra") {
		t.Errorf("err = %v, want a conflict naming extra", err)
	}
}

func langOp(codes ...any) operation {
	return operation{path: "/x", verb: "get", params: []any{map[string]any{
		"in": "query", "name": "lang", "schema": map[string]any{"enum": codes, "default": "en"},
	}}}
}

func TestRenderLangsStatesTheWidestListWhenOthersAreSubsets(t *testing.T) {
	got := renderLangs([]domainInfo{
		{segment: "reports", ops: []operation{langOp("en", "hi")}},
		{segment: "astrology", ops: []operation{langOp("en", "hi", "zh-Hans")}},
		{segment: "location", ops: []operation{{path: "/y", verb: "get"}}},
	})
	if !strings.Contains(got, "3+ languages: `en`, `hi`, `zh-Hans`") {
		t.Errorf("note does not state the widest list: %s", got)
	}
	if !strings.Contains(got, "Supported: `roxy.Reports`, `roxy.Astrology`. English-only: `roxy.Location`.") {
		t.Errorf("accessor lists wrong: %s", got)
	}
}

// facadeSignature runs writeWrapper over one generated client method and returns
// the facade signature line it emits.
func facadeSignature(t *testing.T, client string) string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "client.go", "package roxyapi\n"+client, 0)
	if err != nil {
		t.Fatal(err)
	}
	var fn *ast.FuncDecl
	for _, decl := range file.Decls {
		if f, ok := decl.(*ast.FuncDecl); ok {
			fn = f
		}
	}
	var b strings.Builder
	writeWrapper(&b, fset, "LanguagesService", fn, declaredTypes(file))
	for _, line := range strings.Split(b.String(), "\n") {
		if strings.HasPrefix(line, "func ") {
			return line
		}
	}
	t.Fatalf("no facade method emitted:\n%s", b.String())
	return ""
}

func TestAnAddedQueryParameterKeepsTheFacadeSignature(t *testing.T) {
	before := facadeSignature(t, `func (c *ClientWithResponses) ListLanguagesWithResponse(ctx context.Context, reqEditors ...RequestEditorFn) (*ListLanguagesResponse, error)`)
	after := facadeSignature(t, `type ListLanguagesParams struct{ Lang *string }
func (c *ClientWithResponses) ListLanguagesWithResponse(ctx context.Context, params *ListLanguagesParams, reqEditors ...RequestEditorFn) (*ListLanguagesResponse, error)`)
	if before != after {
		t.Errorf("signature moved when a query parameter was added:\n%s\n%s", before, after)
	}
	withBody := facadeSignature(t, `func (c *ClientWithResponses) GetHoraWithResponse(ctx context.Context, id string, body GetHoraJSONRequestBody, reqEditors ...RequestEditorFn) (*GetHoraResponse, error)`)
	if !strings.Contains(withBody, "id string, params *GetHoraParams, body GetHoraJSONRequestBody") {
		t.Errorf("params is not between the path parameters and the body: %s", withBody)
	}
}

func TestFacadeBreaksListRemovedAndRetypedMethodsOnly(t *testing.T) {
	base := facadeSignatures([]byte(`package roxyapi
func (s *UsageService) GetUsageStats(ctx context.Context, reqEditors ...RequestEditorFn) (*GetUsageStatsResponse, error)
func (s *DreamsService) GetDreamSymbol(ctx context.Context, id string, params *GetDreamSymbolParams, reqEditors ...RequestEditorFn) (*GetDreamSymbolResponse, error)
func (s *DreamsService) GetRandomSymbols(ctx context.Context, params *GetRandomSymbolsParams, reqEditors ...RequestEditorFn) (*GetRandomSymbolsResponse, error)
`))
	current := facadeSignatures([]byte(`package roxyapi
func (s *UsageService) GetUsageStats(ctx context.Context, params *GetUsageStatsParams, reqEditors ...RequestEditorFn) (*GetUsageStatsResponse, error)
func (s *DreamsService) GetDreamSymbol(c context.Context, symbol string, p *GetDreamSymbolParams, editors ...RequestEditorFn) (*GetDreamSymbolResponse, error)
func (s *DreamsService) SearchDreamSymbols(ctx context.Context, params *SearchDreamSymbolsParams, reqEditors ...RequestEditorFn) (*SearchDreamSymbolsResponse, error)
`))
	got := facadeBreaks(base, current)
	want := []string{
		"DreamsService.GetRandomSymbols: removed",
		"UsageService.GetUsageStats: (context.Context, ...RequestEditorFn) (*GetUsageStatsResponse, error) -> (context.Context, *GetUsageStatsParams, ...RequestEditorFn) (*GetUsageStatsResponse, error)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("breaks:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if breaks := facadeBreaks(current, current); len(breaks) != 0 {
		t.Errorf("an unchanged facade reported breaks: %v", breaks)
	}
}
