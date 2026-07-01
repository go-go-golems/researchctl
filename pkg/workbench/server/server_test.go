package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/workbench/server"
	"github.com/rs/zerolog"
)

func newTestServer(t *testing.T) *server.Server {
	t.Helper()

	workspace := t.TempDir()
	workbench, err := server.New(context.Background(), server.Config{
		Workspace:     workspace,
		ArtifactsDir:  filepath.Join(workspace, "artifacts"),
		SessionDBPath: filepath.Join(workspace, ".researchctl", "workbench.sqlite"),
		Logger:        zerolog.Nop(),
	})
	if err != nil {
		t.Fatalf("new workbench server: %v", err)
	}
	t.Cleanup(func() { _ = workbench.Close() })
	return workbench
}

func TestHealthReturnsNormalizedPaths(t *testing.T) {
	workbench := newTestServer(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/workbench/health", nil)
	workbench.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var payload server.HealthResponse
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if !payload.OK || payload.Workspace == "" || payload.ArtifactsDir == "" || payload.SessionDBPath == "" {
		t.Fatalf("incomplete health response: %#v", payload)
	}
	if !filepath.IsAbs(payload.Workspace) || !filepath.IsAbs(payload.ArtifactsDir) || !filepath.IsAbs(payload.SessionDBPath) {
		t.Fatalf("expected absolute paths: %#v", payload)
	}
}

func TestREPLSessionUsesLocalProtobufJSONHandlerAndWorkbenchModules(t *testing.T) {
	workbench := newTestServer(t)

	createRec := httptest.NewRecorder()
	createReq := httptest.NewRequest(http.MethodPost, "/api/sessions", nil)
	workbench.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create session: status %d body %s", createRec.Code, createRec.Body.String())
	}

	var createPayload map[string]any
	if err := json.NewDecoder(createRec.Body).Decode(&createPayload); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if _, ok := createPayload["schemaVersion"]; !ok {
		t.Fatalf("expected protobuf JSON schemaVersion in create response, got %s", createRec.Body.String())
	}
	session, ok := createPayload["session"].(map[string]any)
	if !ok {
		t.Fatalf("expected session object, got %#v", createPayload)
	}
	sessionID, ok := session["id"].(string)
	if !ok || sessionID == "" {
		t.Fatalf("expected session id, got %#v", session)
	}

	source := `const researchctl = require("researchctl"); const codesign = require("codesign"); typeof researchctl.project + ":" + typeof codesign.runSpec`
	body := bytes.NewBufferString(`{"schemaVersion":1,"source":` + strconvQuote(source) + `}`)
	evalRec := httptest.NewRecorder()
	evalReq := httptest.NewRequest(http.MethodPost, "/api/sessions/"+sessionID+"/evaluate", body)
	evalReq.Header.Set("Content-Type", "application/json")
	workbench.ServeHTTP(evalRec, evalReq)
	if evalRec.Code != http.StatusOK {
		t.Fatalf("evaluate: status %d body %s", evalRec.Code, evalRec.Body.String())
	}
	if !strings.Contains(evalRec.Body.String(), `"schemaVersion"`) {
		t.Fatalf("expected protobuf JSON evaluate response, got %s", evalRec.Body.String())
	}
	if !strings.Contains(evalRec.Body.String(), "function:function") {
		t.Fatalf("expected both workbench modules to be available, got %s", evalRec.Body.String())
	}
}

func strconvQuote(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}
