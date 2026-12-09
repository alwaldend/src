package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"git.alwaldend.com/alwaldend/src/projects/al/pkg/al"
)

const usersPath = "/api/2.0/mlflow/users"

type identity struct {
	Provider string `json:"provider_id"`
	Subject  string `json:"subject"`
}

type account struct {
	Username string `json:"username"`
	Admin    bool   `json:"is_admin"`
	Service  bool   `json:"is_service_account"`
}

type mlflow struct {
	origin *url.URL
	client *http.Client
}

func newMLflow(dnsFile string) (*mlflow, error) {
	var dns struct {
		Records struct {
			Local struct {
				A struct{ Name string }
			}
		}
	}
	data, err := os.ReadFile(dnsFile)
	if err != nil || json.Unmarshal(data, &dns) != nil {
		return nil, errors.New("cannot read MLflow DNS configuration")
	}
	host := dns.Records.Local.A.Name
	if host == "" || strings.ContainsAny(host, "/:@?#") {
		return nil, errors.New("invalid MLflow DNS name")
	}
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if path := os.Getenv("MLFLOW_TRACKING_CLIENT_CERT_PATH"); path != "" {
		cert, err := tls.LoadX509KeyPair(path, path)
		if err != nil {
			return nil, errors.New("cannot load MLflow client certificate and key")
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}
	if path := os.Getenv("MLFLOW_TRACKING_SERVER_CERT_PATH"); path != "" {
		pem, err := os.ReadFile(path)
		roots, rootErr := x509.SystemCertPool()
		if err != nil || rootErr != nil || !roots.AppendCertsFromPEM(pem) {
			return nil, errors.New("cannot load MLflow server CA certificate")
		}
		tlsConfig.RootCAs = roots
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = tlsConfig
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, errors.New("cannot create MLflow session")
	}
	return &mlflow{
		origin: &url.URL{Scheme: "https", Host: host},
		client: &http.Client{
			Jar:           jar,
			Transport:     transport,
			Timeout:       30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (m *mlflow) request(ctx context.Context, method string, endpoint *url.URL, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("cannot prepare MLflow request")
	}
	if len(body) != 0 {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", m.origin.String())
	}
	response, err := m.client.Do(req)
	if err != nil {
		return nil, errors.New("MLflow request failed")
	}
	return response, nil
}

func (m *mlflow) login(ctx context.Context, authorize func(*url.URL) (*al.VaultOidc, error)) error {
	response, err := m.request(ctx, http.MethodGet, m.origin.JoinPath("login"), nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusFound {
		return fmt.Errorf("MLflow OIDC login returned HTTP %d", response.StatusCode)
	}
	location, err := response.Location()
	if err != nil {
		return errors.New("MLflow login omitted the Vault authorization URL")
	}
	callback, err := url.Parse(location.Query().Get("redirect_uri"))
	if err != nil || callback.String() != m.origin.JoinPath("callback").String() {
		return errors.New("MLflow advertised an unexpected OIDC callback")
	}
	code, err := authorize(location)
	if err != nil {
		return fmt.Errorf("authorize MLflow login through Vault: %w", err)
	}
	if code.Code == "" || code.State == "" || code.State != location.Query().Get("state") {
		return errors.New("Vault returned an incomplete or mismatched OIDC authorization")
	}
	callback.RawQuery = url.Values{"state": {code.State}, "code": {code.Code}}.Encode()
	callbackResponse, err := m.request(ctx, http.MethodGet, callback, nil)
	if err != nil {
		return err
	}
	defer callbackResponse.Body.Close()
	if callbackResponse.StatusCode != http.StatusFound {
		return fmt.Errorf("MLflow OIDC callback returned HTTP %d", callbackResponse.StatusCode)
	}
	return nil
}

func (m *mlflow) api(ctx context.Context, method, path string, body []byte, value any) (int, error) {
	response, err := m.request(ctx, method, m.origin.JoinPath(path), body)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusOK && value != nil {
		if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(value); err != nil {
			return 0, errors.New("invalid MLflow account response")
		}
	}
	return response.StatusCode, nil
}

func (m *mlflow) reconcile(ctx context.Context, username string, expected identity) error {
	var operator account
	status, err := m.api(ctx, http.MethodGet, usersPath+"/current", nil, &operator)
	if err != nil {
		return err
	}
	if status != http.StatusOK || !operator.Admin || operator.Service || operator.Username == "" {
		return fmt.Errorf("MLflow did not recognize the Vault operator as a human administrator (HTTP %d)", status)
	}
	path := usersPath + "/" + username
	var current account
	status, err = m.api(ctx, http.MethodGet, path, nil, &current)
	if err != nil {
		return err
	}
	switch status {
	case http.StatusNotFound:
		body, err := json.Marshal(map[string]any{
			"username": username, "display_name": "Terraform Gateway",
			"is_admin": true, "is_service_account": true,
			"service_account_source": expected.Provider, "subject": expected.Subject,
		})
		if err != nil {
			return fmt.Errorf("encode service account: %w", err)
		}
		status, err = m.api(ctx, http.MethodPost, usersPath, body, nil)
		if err != nil {
			return err
		}
		if status != http.StatusCreated {
			return fmt.Errorf("MLflow service account creation returned HTTP %d", status)
		}
	case http.StatusOK:
		if current.Username != username || !current.Admin || !current.Service {
			return errors.New("existing MLflow account is not the expected administrator service account")
		}
	default:
		return fmt.Errorf("MLflow service account lookup returned HTTP %d", status)
	}

	var identities []identity
	status, err = m.api(ctx, http.MethodGet, path+"/identities", nil, &identities)
	if err != nil {
		return err
	}
	if status != http.StatusOK || len(identities) != 1 || identities[0] != expected {
		return fmt.Errorf("MLflow account has an unexpected identity binding (HTTP %d)", status)
	}
	return nil
}

func run(ctx context.Context, configFile, dnsFile, metadataPath string) (err error) {
	cfg, err := al.LoadConfigs(ctx, configFile)
	if err != nil {
		return err
	}
	vault := al.NewVault(cfg)
	defer func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = errors.Join(err, vault.Stop(stopCtx))
	}()
	operator, err := vault.Client(ctx, "", "token_helper").Get()
	if err != nil {
		return fmt.Errorf("load operator Vault login: %w", al.SanitizeVaultError(err))
	}
	workload, err := vault.Client(ctx, "", "mlflow_gateway").Get()
	if err != nil {
		return fmt.Errorf("authenticate the MLflow AppRole: %w", al.SanitizeVaultError(err))
	}
	metadata, err := workload.Client.KVv2("secrets").Get(ctx, metadataPath)
	if err != nil {
		return fmt.Errorf("read gateway identity metadata: %w", al.SanitizeVaultError(err))
	}
	username, _ := metadata.Data["username"].(string)
	provider, _ := metadata.Data["provider_id"].(string)
	subject, _ := metadata.Data["subject"].(string)
	if username == "" || strings.ContainsAny(username, "/?#%") || username == "." || username == ".." ||
		provider == "" || subject == "" {
		return errors.New("invalid gateway identity metadata")
	}
	service, err := newMLflow(dnsFile)
	if err != nil {
		return err
	}
	defer service.client.CloseIdleConnections()
	defer func() {
		logoutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if len(service.client.Jar.Cookies(service.origin)) == 0 {
			return
		}
		response, logoutErr := service.request(logoutCtx, http.MethodGet, service.origin.JoinPath("logout"), nil)
		if logoutErr == nil {
			response.Body.Close()
			if response.StatusCode != http.StatusFound {
				logoutErr = fmt.Errorf("MLflow logout returned HTTP %d", response.StatusCode)
			}
		}
		err = errors.Join(err, logoutErr)
	}()
	if err := service.login(ctx, func(location *url.URL) (*al.VaultOidc, error) {
		return vault.OidcLoginContext(ctx, operator.Client, location)
	}); err != nil {
		return err
	}
	return service.reconcile(ctx, username, identity{Provider: provider, Subject: subject})
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "expected AL configuration, DNS configuration, and Vault metadata path")
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("MLflow Terraform administrator account binding verified")
}
