package provider

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const maxResponseSize = 8 << 20

var errMissing = errors.New("MLflow resource does not exist")

type gatewayClient struct {
	baseURL  *url.URL
	http     *http.Client
	token    string
	username string
	password string
}

func newClient(address string) (*gatewayClient, error) {
	base, err := url.Parse(address)
	if err != nil || base.Hostname() == "" || base.User != nil || base.RawQuery != "" ||
		base.ForceQuery || base.Fragment != "" || base.Opaque != "" {
		return nil, errors.New("set MLFLOW_TRACKING_URI or tracking_uri to a server URL without credentials, query, or fragment")
	}
	ip := net.ParseIP(base.Hostname())
	if base.Scheme != "https" && !(base.Scheme == "http" && ip != nil && ip.IsLoopback()) {
		return nil, errors.New("the tracking URI requires HTTPS or literal loopback HTTP")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if path := os.Getenv("MLFLOW_TRACKING_SERVER_CERT_PATH"); path != "" {
		certificates, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.New("cannot read MLFLOW_TRACKING_SERVER_CERT_PATH")
		}
		roots, err := x509.SystemCertPool()
		if err != nil || !roots.AppendCertsFromPEM(certificates) {
			return nil, errors.New("cannot load trust roots from MLFLOW_TRACKING_SERVER_CERT_PATH")
		}
		tlsConfig.RootCAs = roots
	}
	if path := os.Getenv("MLFLOW_TRACKING_CLIENT_CERT_PATH"); path != "" {
		certificate, err := tls.LoadX509KeyPair(path, path)
		if err != nil {
			return nil, errors.New("MLFLOW_TRACKING_CLIENT_CERT_PATH must point to a PEM containing the client certificate and key")
		}
		tlsConfig.Certificates = []tls.Certificate{certificate}
	}
	transport.TLSClientConfig = tlsConfig

	return &gatewayClient{
		baseURL: base,
		http: &http.Client{
			Transport: transport,
			Timeout:   60 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		token:    os.Getenv("MLFLOW_TRACKING_TOKEN"),
		username: os.Getenv("MLFLOW_TRACKING_USERNAME"),
		password: os.Getenv("MLFLOW_TRACKING_PASSWORD"),
	}, nil
}

func (c *gatewayClient) call(ctx context.Context, method, collection, action string, query url.Values, input, output any) error {
	endpoint := c.baseURL.JoinPath("api/3.0/mlflow/gateway", collection, action)
	endpoint.RawQuery = query.Encode()
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return fmt.Errorf("encode MLflow %s request: %w", action, err)
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), body)
	if err != nil {
		return fmt.Errorf("build MLflow %s request", action)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	} else if c.username != "" {
		request.SetBasicAuth(c.username, c.password)
	}

	response, err := c.http.Do(request)
	if err != nil {
		// Transport errors can contain request details, including authorization headers.
		return fmt.Errorf("MLflow %s %s request could not be completed", collection, action)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil || len(data) > maxResponseSize {
		return fmt.Errorf("cannot read MLflow %s %s response", collection, action)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var failure struct {
			Code string `json:"error_code"`
		}
		if response.StatusCode == http.StatusNotFound &&
			json.Unmarshal(data, &failure) == nil && failure.Code == "RESOURCE_DOES_NOT_EXIST" {
			return errMissing
		}
		return fmt.Errorf("MLflow %s %s returned HTTP %d", collection, action, response.StatusCode)
	}
	if output != nil && (strings.TrimSpace(string(data)) == "null" || json.Unmarshal(data, output) != nil) {
		return fmt.Errorf("invalid MLflow %s %s response", collection, action)
	}
	return nil
}
