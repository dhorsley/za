package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type testTarEntry struct {
	name     string
	body     string
	typeflag byte
	mode     int64
}

func buildTestTar(t *testing.T, entries []testTarEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, e := range entries {
		tf := e.typeflag
		if tf == 0 {
			tf = tar.TypeReg
		}
		mode := e.mode
		if mode == 0 {
			mode = 0644
		}
		h := &tar.Header{Name: e.name, Typeflag: tf, Mode: mode, Size: int64(len(e.body))}
		if tf != tar.TypeReg && tf != tar.TypeRegA {
			h.Size = 0
			if tf == tar.TypeSymlink {
				h.Linkname = e.body
			}
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatalf("WriteHeader(%q): %v", e.name, err)
		}
		if tf == tar.TypeReg || tf == tar.TypeRegA {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatalf("Write(%q): %v", e.name, err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar close: %v", err)
	}
	return buf.Bytes()
}

func TestExtractBundleValid(t *testing.T) {
	dir := t.TempDir()
	data := buildTestTar(t, []testTarEntry{
		{name: "main_script.txt", body: "main.za"},
		{name: "main.za", body: "println 1\n"},
		{name: "lib", typeflag: tar.TypeDir},
		{name: "lib/mod.za", body: "static x = 1\n"},
	})
	meta, err := extractBundleTarToDir(dir, data)
	if err != nil {
		t.Fatalf("extractBundleTarToDir: %v", err)
	}
	if meta.MainScript != "main.za" || meta.ModuleCount != 1 {
		t.Fatalf("metadata = %#v", meta)
	}
	got, err := os.ReadFile(filepath.Join(dir, "main.za"))
	if err != nil || string(got) != "println 1\n" {
		t.Fatalf("extracted main.za = %q, err=%v", got, err)
	}
	got, err = os.ReadFile(filepath.Join(dir, "lib", "mod.za"))
	if err != nil || string(got) != "static x = 1\n" {
		t.Fatalf("extracted lib/mod.za = %q, err=%v", got, err)
	}
}

func TestExtractBundleRejectsUnsafeEntries(t *testing.T) {
	cases := []struct {
		name string
		tar  []testTarEntry
	}{
		{
			name: "parent traversal",
			tar: []testTarEntry{
				{name: "main_script.txt", body: "main.za"},
				{name: "../outside.za", body: "bad"},
			},
		},
		{
			name: "absolute path",
			tar: []testTarEntry{
				{name: "/tmp/za-absolute.za", body: "bad"},
				{name: "main_script.txt", body: "main.za"},
			},
		},
		{
			name: "symlink entry",
			tar: []testTarEntry{
				{name: "main_script.txt", body: "main.za"},
				{name: "link", typeflag: tar.TypeSymlink, body: "main.za"},
			},
		},
		{
			name: "main script traversal",
			tar: []testTarEntry{
				{name: "main_script.txt", body: "../outside.za"},
				{name: "main.za", body: "ok"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			dir := filepath.Join(base, "extract")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			_, err := extractBundleTarToDir(dir, buildTestTar(t, tc.tar))
			if err == nil {
				t.Fatalf("expected extraction to reject %s", tc.name)
			}
			if _, statErr := os.Stat(filepath.Join(base, "outside.za")); statErr == nil {
				t.Fatalf("archive wrote outside extraction directory")
			}
		})
	}
}

func TestExtractBundleRejectsMalformedTar(t *testing.T) {
	dir := t.TempDir()
	if _, err := extractBundleTarToDir(dir, []byte("not a valid tar archive")); err == nil {
		t.Fatal("expected malformed tar to fail")
	}
}

func TestExtractBundleWithManifest(t *testing.T) {
	dir := t.TempDir()
	manifest := BundleManifest{
		SchemaVersion:       1,
		BundleFormatVersion: "1.0",
		ZaVersion:           "test",
		Platform:            "linux/amd64",
		MainScript:          BundleManifestFile{Path: "main.za", Size: 5, SHA256: bundleSHA256([]byte("main\n"))},
		Modules:             []BundleManifestFile{},
		ExtraFiles:          []BundleManifestFile{},
		NativeDependencies:  []string{},
	}
	mbytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	data := buildTestTar(t, []testTarEntry{
		{name: "main_script.txt", body: "main.za"},
		{name: "main.za", body: "main\n"},
		{name: bundleManifestName, body: string(mbytes)},
	})
	meta, err := extractBundleTarToDir(dir, data)
	if err != nil {
		t.Fatalf("extractBundleTarToDir: %v", err)
	}
	if meta.Manifest == nil || meta.Manifest.SchemaVersion != 1 {
		t.Fatalf("manifest not parsed: %#v", meta.Manifest)
	}
	if len(meta.Modules) != 0 {
		t.Fatalf("manifest should not be counted as module: %#v", meta.Modules)
	}
}

func TestCreateBundleTarIncludesManifest(t *testing.T) {
	data, err := createBundleTar("main.za", []byte("println 1\n"), nil, []byte("fake-za-binary"), false, nil)
	if err != nil {
		t.Fatalf("createBundleTar: %v", err)
	}
	meta, err := extractBundleTarToDir(t.TempDir(), data)
	if err != nil {
		t.Fatalf("extractBundleTarToDir: %v", err)
	}
	if meta.Manifest == nil {
		t.Fatal("bundle manifest missing")
	}
	if meta.Manifest.MainScript.Path != "main.za" {
		t.Fatalf("manifest main_script = %#v", meta.Manifest.MainScript)
	}
	if meta.Manifest.MainScript.SHA256 != bundleSHA256([]byte("println 1\n")) {
		t.Fatalf("manifest main hash mismatch: %s", meta.Manifest.MainScript.SHA256)
	}
	if meta.Manifest.ZaBinarySHA256 == "" || meta.Manifest.Platform == "" {
		t.Fatalf("manifest missing interpreter/platform metadata: %#v", meta.Manifest)
	}
}
