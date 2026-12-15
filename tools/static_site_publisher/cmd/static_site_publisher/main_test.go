package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// TestPublication uses the packaged rclone with a local remote and real files.
func TestPublication(t *testing.T) {
	rclone, err := runfiles.Rlocation(os.Getenv("RCLONE"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	write := func(name, content string) string {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	t.Setenv("RCLONE_CONFIG", write("rclone.conf", "[remote]\ntype = alias\nremote = "+root+"/remote\n"))
	t.Setenv("BUILD_WORKING_DIRECTORY", root)
	buckets := write("buckets.json", `{"config":"settings","content":"web","state":"private"}`)
	config := write("local.json", `{"sites":["a.example","b.example"]}`)
	run := func(success bool, args ...string) {
		t.Helper()
		cmd := newCommand()
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(append([]string{"--rclone", rclone, "--buckets", buckets, "--config", config}, args...))
		if err := cmd.ExecuteContext(t.Context()); (err == nil) != success {
			t.Fatalf("%v: expected success=%t, got %v", args, success, err)
		}
	}

	run(true, "config", "--dry-run")
	if _, err := os.Stat(filepath.Join(root, "remote/settings/config.json")); !os.IsNotExist(err) {
		t.Fatal("dry run wrote config")
	}
	run(true, "config")
	if read("remote/settings/config.json") != read("local.json") {
		t.Fatal("wrong startup document")
	}
	const pointer = "remote/web/sites/a.example/current.json"
	const other = "remote/web/sites/b.example/current.json"
	write(other, `{"release":"untouched"}`)
	write("public/index.html", "first")
	write("public/img/logo.svg", "logo")
	release := func() string {
		t.Helper()
		var p struct{ Release string }
		if err := json.Unmarshal([]byte(read(pointer)), &p); err != nil || p.Release == "" {
			t.Fatalf("invalid release pointer: %v", err)
		}
		return "remote/web/sites/a.example/releases/" + p.Release + "/"
	}
	run(true, "site", "--host", "a.example", "--dir", "public")
	first := release()
	write("public/index.html", "second")
	run(true, "site", "--host", "a.example", "--dir", "public")
	second := release()
	if read(first+"index.html") != "first" || read(second+"index.html") != "second" || read(second+"img/logo.svg") != "logo" {
		t.Fatal("release lost files or changed earlier content")
	}
	run(true, "site", "--host", "a.example", "--dir", "public", "--dry-run")
	run(false, "site", "--host", "unknown.example", "--dir", "public")
	run(false, "site", "--host", "a.example", "--dir", "public/img")
	if err := os.Symlink(config, filepath.Join(root, "public/leak")); err != nil {
		t.Fatal(err)
	}
	run(false, "site", "--host", "a.example", "--dir", "public")
	if err := os.Remove(filepath.Join(root, "public/leak")); err != nil {
		t.Fatal(err)
	}
	write("remote/web/sites/b.example/releases", "block directory creation")
	run(false, "site", "--host", "b.example", "--dir", "public")
	if release() != second || read(other) != `{"release":"untouched"}` {
		t.Fatal("failed publication moved a pointer")
	}
	write("buckets.json", `{"config":"private","content":"web","state":"private"}`)
	run(false, "config")
	if _, err := os.Stat(filepath.Join(root, "remote/private")); !os.IsNotExist(err) {
		t.Fatal("publisher touched the state bucket")
	}
}
