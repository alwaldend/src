package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"git.alwaldend.com/alwaldend/src/tools/go/pkg/sensitiveerr"
	"github.com/golang-jwt/jwt/v4"
)

// endpoints groups the service locations for a publication.
type endpoints struct {
	// storage is the S3-compatible origin.
	storage string
	// iam is the token endpoint and JWT audience.
	iam string
	// images receives Compute image creation requests.
	images string
	// operations is the base URL for operation status.
	operations string
	// wait limits the asynchronous operation.
	wait time.Duration
}

// authenticate exchanges a short-lived service account assertion for an IAM token.
func (api endpoints) authenticate(ctx context.Context) (string, error) {
	data, err := os.ReadFile(os.Getenv("YC_SERVICE_ACCOUNT_KEY_FILE"))
	if err != nil {
		return "", fmt.Errorf("read YC_SERVICE_ACCOUNT_KEY_FILE: %w", err)
	}
	var key struct {
		// ID selects the signing key.
		ID string `json:"id"`
		// Account identifies the service account issuing the assertion.
		Account string `json:"service_account_id"`
		// Private holds the PEM signing key supplied by the caller.
		Private string `json:"private_key"`
	}
	if err := json.Unmarshal(data, &key); err != nil {
		return "", sensitiveerr.WithContext("decode service account key", err)
	}
	if key.ID == "" || key.Account == "" {
		return "", fmt.Errorf("missing key or service account ID")
	}
	private, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(key.Private))
	if err != nil {
		return "", sensitiveerr.WithContext("parse service account key", err)
	}
	now := time.Now()
	assertion := jwt.NewWithClaims(jwt.SigningMethodPS256, jwt.MapClaims{
		"iss": key.Account, "aud": api.iam, "iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(),
	})
	assertion.Header["kid"] = key.ID
	signed, err := assertion.SignedString(private)
	if err != nil {
		return "", sensitiveerr.WithContext("sign IAM assertion", err)
	}
	var response struct {
		// Token authorizes Compute requests.
		Token string `json:"iamToken"`
	}
	if err := requestJSON(ctx, api.iam, "", map[string]string{"jwt": signed}, &response); err != nil {
		return "", fmt.Errorf("request IAM token: %w", err)
	}
	if response.Token == "" {
		return "", fmt.Errorf("IAM returned no token")
	}
	return response.Token, nil
}

// verifiedDigest checks the single sha256sum entry produced alongside the disk.
func verifiedDigest(disk, checksum string) (string, error) {
	expected, err := os.ReadFile(checksum)
	if err != nil {
		return "", fmt.Errorf("read checksum: %w", err)
	}
	file, err := os.Open(disk)
	if err != nil {
		return "", fmt.Errorf("open disk: %w", err)
	}
	hash := sha256.New()
	_, readErr := io.Copy(hash, file)
	if err := errors.Join(readErr, file.Close()); err != nil {
		return "", fmt.Errorf("hash disk: %w", err)
	}
	digest := fmt.Sprintf("%x", hash.Sum(nil))
	if string(expected) != digest+"  "+filepath.Base(disk)+"\n" {
		return "", fmt.Errorf("checksum mismatch for %q", filepath.Base(disk))
	}
	return digest, nil
}

// upload retains the disk and returns a short-lived private GET URL.
func (api endpoints) upload(ctx context.Context, aws, bucket, object, disk string) (string, error) {
	location := "s3://" + bucket + "/" + object
	args := []string{"--endpoint-url", api.storage, "--region", "ru-central1", "s3"}
	env := []string{
		"AWS_CONFIG_FILE=" + os.DevNull,
		"AWS_SHARED_CREDENTIALS_FILE=" + os.DevNull,
		"AWS_REQUEST_CHECKSUM_CALCULATION=when_required",
	}
	for _, key := range []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "RUNFILES_DIR", "RUNFILES", "RUNFILES_MANIFEST_FILE", "PATH", "TMPDIR"} {
		if value := os.Getenv(key); value != "" {
			env = append(env, key+"="+value)
		}
	}
	if os.Getenv("AWS_ACCESS_KEY_ID") == "" || os.Getenv("AWS_SECRET_ACCESS_KEY") == "" {
		return "", fmt.Errorf("missing storage credentials")
	}
	upload := exec.CommandContext(ctx, aws, append(args, "cp", "--only-show-errors", disk, location)...)
	upload.Env = env
	if err := upload.Run(); err != nil {
		return "", fmt.Errorf("upload disk: %w", err)
	}
	sign := exec.CommandContext(ctx, aws, append(args, "presign", location, "--expires-in", "1800")...)
	sign.Env = env
	data, err := sign.Output()
	if err != nil {
		return "", sensitiveerr.WithContext("sign private download", err)
	}
	uri := strings.TrimSpace(string(data))
	parsed, err := url.Parse(uri)
	if err != nil {
		return "", sensitiveerr.WithContext("parse signed URL", err)
	}
	if !strings.HasPrefix(uri, api.storage+"/") || parsed.Path != "/"+bucket+"/"+object || parsed.Query().Get("X-Amz-Signature") == "" {
		return "", fmt.Errorf("invalid signed storage URL")
	}
	return uri, nil
}

// requestJSON excludes sensitive request and response data from errors.
func requestJSON(ctx context.Context, endpoint, token string, body map[string]string, result any) (resultErr error) {
	method := http.MethodGet
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return sensitiveerr.WithContext("encode service request", err)
		}
		method, payload = http.MethodPost, bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, payload)
	if err != nil {
		return sensitiveerr.WithContext("prepare service request", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("request interrupted: %w", ctx.Err())
		}
		return sensitiveerr.WithContext("contact cloud service", err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close service response: %w", err))
		}
	}()
	if response.StatusCode/100 != 2 {
		return fmt.Errorf("cloud service returned HTTP %d", response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(result); err != nil {
		return sensitiveerr.WithContext("decode service response", err)
	}
	return nil
}

// operation contains only the status and public identifiers needed by the caller.
type operation struct {
	// ID identifies the import to poll.
	ID string `json:"id"`
	// Done marks a terminal operation.
	Done bool `json:"done"`
	// Error excludes provider messages that may contain the signed URI.
	Error *struct {
		// Code identifies the failed operation status.
		Code int `json:"code"`
	} `json:"error"`
	// Response describes the registered image.
	Response struct {
		// ID identifies the new image.
		ID string `json:"id"`
		// Status determines whether the image can be used.
		Status string `json:"status"`
	} `json:"response"`
}

// create requests an import without copying the signed URL into image metadata.
func (api endpoints) create(ctx context.Context, token, folder, family, name, uri string) (operation, error) {
	var op operation
	body := map[string]string{"folderId": folder, "family": family, "name": name, "uri": uri}
	if err := requestJSON(ctx, api.images, token, body, &op); err != nil {
		return operation{}, fmt.Errorf("start import: %w", err)
	}
	if op.ID == "" {
		return operation{}, fmt.Errorf("Compute returned no operation ID")
	}
	return op, nil
}

// waitReady waits for completion and rejects incomplete or failed image results.
func (api endpoints) waitReady(ctx context.Context, token string, op operation) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, api.wait)
	defer cancel()
	endpoint := api.operations + url.PathEscape(op.ID)
	for !op.Done {
		op = operation{}
		if err := requestJSON(ctx, endpoint, token, nil, &op); err != nil {
			return "", fmt.Errorf("read operation: %w", err)
		}
		if !op.Done {
			select {
			case <-ctx.Done():
				return "", fmt.Errorf("import interrupted: %w", ctx.Err())
			case <-time.After(5 * time.Second):
			}
		}
	}
	if op.Error != nil {
		return "", fmt.Errorf("Compute import failed with code %d", op.Error.Code)
	}
	if op.Response.Status != "READY" || op.Response.ID == "" {
		return "", fmt.Errorf("Compute did not return a ready image")
	}
	return op.Response.ID, nil
}
