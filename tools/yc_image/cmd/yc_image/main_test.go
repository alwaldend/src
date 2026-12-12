package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/golang-jwt/jwt/v4"
)

// TestPublication exercises the real CLI and S3 signer against loopback services.
func TestPublication(t *testing.T) {
	aws, err := runfiles.Rlocation(os.Getenv("AWS_CLI"))
	if err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	keyFile := filepath.Join(dir, "iam.json")
	data, err := json.Marshal(map[string]string{
		"id": "key", "service_account_id": "account",
		"private_key": string(pem.EncodeToMemory(&pem.Block{
			Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key),
		})),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, data, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YC_SERVICE_ACCOUNT_KEY_FILE", keyFile)
	t.Setenv("YC_FOLDER_ID", "folder")
	t.Setenv("AWS_ACCESS_KEY_ID", "local-id")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "local-secret")
	disk := filepath.Join(dir, "appliance.raw")
	if err := os.WriteFile(disk, []byte("upstream disk"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, outcome := range []string{"ready", "upload denied", "import denied", "not ready", "timeout"} {
		t.Run(outcome, func(t *testing.T) {
			cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "POST /token":
					var body map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Error(err)
						return
					}
					token, err := jwt.Parse(body["jwt"], func(token *jwt.Token) (any, error) {
						if token.Method != jwt.SigningMethodPS256 || token.Header["kid"] != "key" {
							return nil, fmt.Errorf("unexpected signing key")
						}
						return &key.PublicKey, nil
					})
					if err != nil || !token.Valid || !token.Claims.(jwt.MapClaims).VerifyIssuer("account", true) {
						t.Error("invalid IAM assertion")
					}
					fmt.Fprint(w, `{"iamToken":"local-token"}`)
				case "PUT /private-bucket/releases/appliance.raw":
					uploaded, err := io.ReadAll(r.Body)
					if err != nil || string(uploaded) != "upstream disk" || !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
						t.Error("unexpected object or missing S3 signature")
					}
					if outcome == "upload denied" {
						http.Error(w, "private-response", http.StatusForbidden)
					}
				case "POST /images":
					var body map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Error(err)
						return
					}
					uri, err := url.Parse(body["uri"])
					if err != nil || uri.Path != "/private-bucket/releases/appliance.raw" || uri.Query().Get("X-Amz-Signature") == "" || uri.Query().Get("X-Amz-Expires") != "1800" {
						t.Error("missing or incorrect download signature")
					}
					if outcome == "upload denied" || r.Header.Get("Authorization") != "Bearer local-token" || body["folderId"] != "folder" || body["family"] != "appliance" || !regexp.MustCompile(`^appliance-[0-9]{14}$`).MatchString(body["name"]) {
						t.Error("unexpected Compute request")
					}
					fmt.Fprint(w, `{"id":"operation"}`)
				case "GET /operations/operation":
					if r.Header.Get("Authorization") != "Bearer local-token" {
						t.Error("missing operation authorization")
					}
					switch outcome {
					case "import denied":
						fmt.Fprint(w, `{"done":true,"error":{"code":7,"message":"private-response"}}`)
					case "not ready":
						fmt.Fprint(w, `{"done":true,"response":{"status":"CREATING","id":"image-id"}}`)
					case "timeout":
						fmt.Fprint(w, `{"done":false}`)
					default:
						fmt.Fprint(w, `{"done":true,"response":{"status":"READY","id":"image-id"}}`)
					}
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer cloud.Close()
			api := endpoints{
				storage: cloud.URL, iam: cloud.URL + "/token", images: cloud.URL + "/images", operations: cloud.URL + "/operations/", wait: time.Minute,
			}
			if outcome == "timeout" {
				api.wait = 50 * time.Millisecond
			}
			cmd := newCommand(api)
			cmd.SetArgs([]string{"--disk", disk, "--family", "appliance", "--bucket", "private-bucket", "--prefix", "releases", "--aws", aws})
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&output)
			err := cmd.ExecuteContext(context.Background())
			success := outcome == "ready"
			if (err == nil) != success || strings.Contains(output.String(), "image-id") != success {
				t.Fatalf("unexpected result: %v, %s", err, output.String())
			}
			if outcome == "upload denied" && !strings.Contains(output.String(), "upload") {
				t.Error("missing upload failure")
			}
			if outcome == "timeout" && !strings.Contains(output.String(), "deadline") {
				t.Error("missing timeout")
			}
			if strings.Contains(output.String(), "X-Amz-") || strings.Contains(output.String(), "local-token") || strings.Contains(output.String(), "private-response") {
				t.Error("disclosed a sensitive service value")
			}
		})
	}
}
