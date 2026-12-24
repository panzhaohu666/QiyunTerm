//go:build !js

package workbench

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/sessionimport"
)

func TestQiyunFinalShellPreviewBeforeSaving(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "conn", "east")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"folder.json":           `{"id":"east","name":"华东","parent_id":"root"}`,
		"a_connect_config.json": `{"id":"a","name":"Gateway","parent_id":"east","host":"gw.example.test","port":2222,"user_name":"ops","password":"never-display","secret_key_id":"dummy","conection_type":100}`,
		"b_connect_config.json": `{"id":"b","name":"Gateway","host":"gw.example.test","port":2222,"user_name":"ops","conection_type":100}`,
		"c_connect_config.json": `{"id":"c","name":"Desktop","host":"rdp.example.test","conection_type":101}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	options := freshOptions(t)
	options.OpenDirectory = func(app.OpenDirectoryOptions) (string, error) { return root, nil }
	state := newTestState(t, options)
	open := func() {
		t.Helper()
		state.Click(hitImportSessions)
		state.Click(hitImportFinalShell)
		if state.modal != modalSessionImportPreview || len(state.hosts) != 0 {
			t.Fatalf("expected preview without saving, modal=%v saved=%d", state.modal, len(state.hosts))
		}
	}
	open()
	_, texts := paintedTexts(state)
	for _, want := range []string{"FinalShell", "Gateway", "华东", "ops", "gw.example.test:2222", "1 duplicate", "1 unsupported", state.messages.Tools.ImportConnectionsOnly} {
		if !contains(texts, want) {
			t.Errorf("missing %q in preview: %q", want, texts)
		}
	}
	for _, hidden := range []string{"never-display", "rdp.example.test", state.messages.Tools.ImportSavePasswords} {
		if contains(texts, hidden) {
			t.Errorf("unexpected %q in preview", hidden)
		}
	}
	state.Click(hitImportPreviewCancel)
	if state.modal != modalNone || len(state.hosts) != 0 || len(newTestState(t, options).hosts) != 0 {
		t.Fatal("cancelled import changed the catalog")
	}
	open()
	state.Click(hitImportConnectionsOnly)
	if state.modal != modalHostImportResult || len(state.hosts) != 1 {
		t.Fatalf("expected just the new SSH host, modal=%v saved=%d", state.modal, len(state.hosts))
	}
	reopened := newTestState(t, options)
	if len(reopened.hosts) != 1 || reopened.hosts[0].Group != "华东" || reopened.hosts[0].Port != 2222 || reopened.hosts[0].User != "ops" {
		t.Fatal("saved connection did not survive reopening")
	}
	reopened.Click(hitImportSessions)
	reopened.Click(hitImportFinalShell)
	if reopened.modal != modalSessionImportPreview || len(reopened.sessionImport.plan.hosts) != 0 || reopened.sessionImport.plan.duplicateHosts != 2 {
		t.Fatal("expected both existing connections to be counted as duplicates")
	}
	_, texts = paintedTexts(reopened)
	if contains(texts, reopened.messages.Tools.FinalShellIncomplete) {
		t.Error("ordinary duplicates should not trigger a parser warning")
	}
	if contains(texts, reopened.messages.Tools.ImportConnectionsOnly) {
		t.Fatal("empty preview still offers import")
	}
}

func TestQiyunFinalShellPreviewScrollsInSmallWindow(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	state.animationsOff = true
	view := gridPageWindow(t, state, gfx.Size{Width: 560, Height: 420})
	var result sessionimport.Result
	for i := 1; i <= 12; i++ {
		result.Entries = append(result.Entries, sessionimport.Entry{
			Name: fmt.Sprintf("server-%02d", i), Host: fmt.Sprintf("node%d.example.test", i),
			Protocol: sessionimport.SSH, Port: 22, User: "ops",
		})
	}
	state.prepareSessionImport(sessionimport.FinalShell, result, false)
	if err := view.Frame(); err != nil {
		t.Fatal(err)
	}
	if err := view.Rest(); err != nil {
		t.Fatal(err)
	}
	if !contains(view.Texts(), "server-01") || contains(view.Texts(), "server-12") {
		t.Fatalf("expected the preview to start at the first row: %q", view.Texts())
	}
	for range 4 {
		if err := view.Scroll(gfx.ScrollEvent{X: 230, Y: 230, DeltaY: 180, Precise: true}); err != nil {
			t.Fatal(err)
		}
		if err := view.Driver().Pump(); err != nil {
			t.Fatal(err)
		}
		if err := view.Rest(); err != nil {
			t.Fatal(err)
		}
	}
	if !contains(view.Texts(), "node12.example.test:22") || len(state.hosts) != 0 {
		t.Fatalf("could not scroll to the last connection before importing: %q", view.Texts())
	}
}

func TestQiyunFinalShellPreviewProtectsHostDetailsAndStaleCatalog(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	state.hostPrivacy = hostPrivacyState{enabled: true, maskName: true, maskAddress: true, maskUser: true}
	state.prepareSessionImport(sessionimport.FinalShell, sessionimport.Result{Entries: []sessionimport.Entry{
		{Name: "Gateway", Group: "PrivateGroup", Host: "gw.example.test", User: "deployuser", Protocol: sessionimport.SSH, Port: 22},
	}}, false)
	_, texts := paintedTexts(state)
	for _, hidden := range []string{"Gateway", "PrivateGroup", "gw.example.test", "deployuser"} {
		if contains(texts, hidden) {
			t.Errorf("privacy mode exposed %q in preview", hidden)
		}
	}
	state.configBase = &configBase{}
	state.Click(hitImportConnectionsOnly)
	if state.modal != modalSessionImportPreview || state.dialogError != state.messages.Tools.ImportPreviewStale || len(state.hosts) != 0 {
		t.Fatal("stale preview must block saving and ask to import again")
	}
	state.Click(hitImportPreviewClose)
	if state.modal != modalNone || len(state.hosts) != 0 {
		t.Fatal("closing the preview saved a host")
	}
}

func TestQiyunFinalShellPreviewWarnsAboutIncompleteData(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "conn")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "private_connect_config.json"), []byte(`{"id":`), 0o600); err != nil {
		t.Fatal(err)
	}
	options := freshOptions(t)
	options.OpenDirectory = func(app.OpenDirectoryOptions) (string, error) { return root, nil }
	state := newTestState(t, options)
	state.animationsOff = true
	view := gridPageWindow(t, state, gfx.Size{Width: 720, Height: 465})
	open := func() {
		t.Helper()
		state.Click(hitImportSessions)
		state.Click(hitImportFinalShell)
		if err := view.Frame(); err != nil {
			t.Fatal(err)
		}
		if err := view.Rest(); err != nil {
			t.Fatal(err)
		}
		if state.modal != modalSessionImportPreview || len(state.hosts) != 0 {
			t.Fatal("expected an unsaved preview")
		}
		if !contains(view.Texts(), "incomplete") || contains(view.Texts(), "private_connect_config") {
			t.Errorf("expected a warning without the source file name: %q", view.Texts())
		}
	}
	open()
	if err := view.ClickLabel(state.messages.SSHConfigDone); err != nil {
		t.Fatal(err)
	}
	if err := view.Rest(); err != nil {
		t.Fatal(err)
	}
	if state.modal != modalNone || state.status != state.messages.Tools.FinalShellNoNewHosts || len(state.hosts) != 0 {
		t.Errorf("Done should close without cancelling or saving: status=%q", state.status)
	}
	if err := os.WriteFile(filepath.Join(dir, "b_connect_config.json"), []byte(`{"id":"b","host":"ok.example.test","user_name":"demo"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	open()
	if !contains(view.Texts(), "ok.example.test") || !contains(view.Texts(), state.messages.Tools.ImportConnectionsOnly) {
		t.Error("valid connection should still be available alongside the warning")
	}
}
