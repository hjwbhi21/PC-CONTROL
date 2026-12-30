package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogueWizard(t *testing.T) {
	p := filepath.Join(t.TempDir(), "apps.json")
	var out bytes.Buffer
	exists := func(s string) bool { return s == `C:\Games\Game.exe` }
	if err := configureApps(strings.NewReader("1\nGame\n\"C:\\Games\\Game.exe\"\n3\ny\n"), &out, p, exists); err != nil {
		t.Fatal(err)
	}
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	list, e := parseAppCatalog(f)
	if e != nil || len(list) != 1 || list[0].Label != "Game" || list[0].Exe != `C:\Games\Game.exe` {
		t.Fatalf("%+v %v", list, e)
	}
}
func TestCatalogueWizardCancelPreservesFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "apps.json")
	original := []byte(`{"apps":[{"id":"one","label":"One","exe":"C:\\Games\\One.exe"}]}`)
	if e := os.WriteFile(p, original, 0600); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e := configureApps(strings.NewReader("2\n1\n3\nn\n0\n"), &out, p, func(string) bool { return true }); e != nil {
		t.Fatal(e)
	}
	got, _ := os.ReadFile(p)
	if !bytes.Equal(got, original) {
		t.Fatal("cancel changed file")
	}
}
func TestCatalogueWizardRejectsInvalidAndMissing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "apps.json")
	var out bytes.Buffer
	if e := configureApps(strings.NewReader("1\nShell\nC:\\Windows\\cmd.exe\n1\nMissing\nC:\\Games\\Missing.exe\n3\ny\n"), &out, p, func(s string) bool { return strings.HasSuffix(s, "cmd.exe") }); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	list, e := parseAppCatalog(f)
	if e != nil || len(list) != 0 {
		t.Fatalf("%+v %v", list, e)
	}
}
func TestCatalogueWizardInvalidExistingPreserved(t *testing.T) {
	p := filepath.Join(t.TempDir(), "apps.json")
	original := []byte("broken")
	os.WriteFile(p, original, 0600)
	var out bytes.Buffer
	if e := configureApps(strings.NewReader("3\ny\n"), &out, p, func(string) bool { return true }); e == nil {
		t.Fatal("invalid catalogue should refuse overwrite")
	}
	got, _ := os.ReadFile(p)
	if !bytes.Equal(got, original) {
		t.Fatal("invalid file overwritten")
	}
}
