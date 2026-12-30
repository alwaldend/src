package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// cluster reads a projected service account to access the local API.
type cluster struct {
	// client verifies the API server against the service CA.
	client *http.Client
	// server is the in-cluster origin.
	server string
	// namespace scopes both the catalog and its Jobs.
	namespace string
	// token points to the bearer token rotated by kubelet.
	token string
}

// connect loads the service CA and namespace shared by all requests.
func connect(server, account string) (cluster, error) {
	ca, err := os.ReadFile(filepath.Join(account, "ca.crt"))
	if err != nil {
		return cluster{}, fmt.Errorf("read cluster CA: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		return cluster{}, errors.New("invalid cluster CA")
	}
	namespace, err := os.ReadFile(filepath.Join(account, "namespace"))
	if err != nil {
		return cluster{}, fmt.Errorf("read service account namespace: %w", err)
	}
	client := &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}},
		Timeout:   10 * time.Second,
	}
	return cluster{client: client, server: server, namespace: string(namespace), token: filepath.Join(account, "token")}, nil
}

// request reads the current token on every call. The caller owns the response body.
func (c cluster) request(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.server+path, body)
	if err != nil {
		return nil, fmt.Errorf("prepare %s request: %w", method, err)
	}
	token, err := os.ReadFile(c.token)
	if err != nil {
		return nil, fmt.Errorf("read service account token: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+string(token))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %s %s: %w", method, path, err)
	}
	return response, nil
}

// application reads only catalog metadata and preserves the entire Kubernetes template.
type application struct {
	// Metadata identifies the launcher and provides its display attributes.
	Metadata struct {
		// Name identifies the entry and names its Job.
		Name string
		// Annotations carry the user-visible name and theme icon.
		Annotations map[string]string
	}
	// Template is the embedded PodTemplateSpec to send back on activation.
	Template json.RawMessage
}

// list requires a complete response before the caller can retire stale entries.
func (c cluster) list(ctx context.Context) (map[string]application, error) {
	path := "/api/v1/namespaces/" + c.namespace + "/podtemplates?labelSelector=" +
		url.QueryEscape("desktop.alwaldend.com/application=true")
	response, err := c.request(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("list PodTemplates: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("list PodTemplates: HTTP %d", response.StatusCode)
	}
	var list struct {
		// Items contains the catalog selected by the API server.
		Items []application
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&list); err != nil {
		return nil, fmt.Errorf("decode PodTemplates: %w", err)
	}
	if list.Items == nil {
		return nil, errors.New("PodTemplate response is missing items")
	}
	apps := make(map[string]application, len(list.Items))
	for _, app := range list.Items {
		if valid(app) {
			apps[app.Metadata.Name] = app
		}
	}
	return apps, nil
}

// refresh reconciles entries after a successful catalog read.
func (c cluster) refresh(ctx context.Context, dir string) error {
	apps, err := c.list(ctx)
	if err != nil {
		return fmt.Errorf("read catalog: %w", err)
	}
	if err := reconcile(dir, apps); err != nil {
		return fmt.Errorf("publish catalog in %q: %w", dir, err)
	}
	return nil
}

// appKey marks Jobs owned by the desktop launcher.
const appKey = "desktop.alwaldend.com/app"

// revisionKey tracks the pod template independently of launcher metadata.
const revisionKey = "desktop.alwaldend.com/revision"

// jobPollInterval bounds API traffic while waiting for Job state to change.
const jobPollInterval = 250 * time.Millisecond

// launch uses the Job name as an atomic claim on the application profile.
func (c cluster) launch(ctx context.Context, name string) error {
	// Leave time for the previous pod's normal termination grace period.
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	for {
		apps, err := c.list(ctx)
		if err != nil {
			return fmt.Errorf("resolve launcher: %w", err)
		}
		app, ok := apps[name]
		if !ok {
			return errors.New("application unavailable")
		}
		revision := fmt.Sprintf("%x", sha256.Sum256(app.Template))
		job, err := json.Marshal(map[string]any{
			"apiVersion": "batch/v1",
			"kind":       "Job",
			"metadata": map[string]any{
				"name":        name,
				"labels":      map[string]string{appKey: name},
				"annotations": map[string]string{revisionKey: revision},
			},
			"spec": map[string]any{"backoffLimit": 0, "ttlSecondsAfterFinished": 0, "template": app.Template},
		})
		if err != nil {
			return fmt.Errorf("encode Job: %w", err)
		}
		jobs := "/apis/batch/v1/namespaces/" + c.namespace + "/jobs"
		response, err := c.request(ctx, http.MethodPost, jobs, bytes.NewReader(job))
		if err != nil {
			return fmt.Errorf("submit Job: %w", err)
		}
		response.Body.Close()
		switch response.StatusCode {
		case http.StatusCreated:
			return nil
		case http.StatusConflict:
			reuse, err := c.reuseJob(ctx, jobs+"/"+name, app, revision)
			if err != nil {
				return fmt.Errorf("resolve conflicting Job %q: %w", name, err)
			}
			if reuse {
				return nil
			}
		default:
			return fmt.Errorf("submit Job: HTTP %d", response.StatusCode)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for Job cleanup: %w", ctx.Err())
		case <-time.After(jobPollInterval):
		}
	}
}

// jobState captures the ownership and lifetime of a single-pod Job.
type jobState struct {
	// Metadata identifies the specific launch observed before any deletion.
	Metadata struct {
		// UID selects the pods of this Job even when its name is reused.
		UID string
		// Labels distinguish the catalog's own Jobs.
		Labels map[string]string
		// Annotations carry the template digest.
		Annotations map[string]string
		// ResourceVersion guards against deleting a changed Job.
		ResourceVersion string
		// DeletionTimestamp signals that cleanup is in progress.
		DeletionTimestamp string
	}
	// Status may still be empty immediately after Job creation.
	Status struct {
		// Active counts pods the controller has created.
		Active int
		// Ready counts available pods.
		Ready int
		// Terminating counts pods that have started shutting down.
		Terminating int
		// Succeeded counts clean exits.
		Succeeded int
		// Failed counts failures, which are never retried here.
		Failed int
		// UncountedTerminatedPods records exits before the counters change.
		UncountedTerminatedPods struct {
			// Succeeded lists pods that closed normally.
			Succeeded []string
			// Failed lists pods that exited with an error.
			Failed []string
		}
	}
}

// readJob returns nil when the previous launch has already disappeared.
func (c cluster) readJob(ctx context.Context, path string) (*jobState, error) {
	response, err := c.request(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("read existing Job: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("read existing Job: HTTP %d", response.StatusCode)
	}
	var job jobState
	if err := json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&job); err != nil {
		return nil, fmt.Errorf("decode existing Job: %w", err)
	}
	return &job, nil
}

// reuseJob keeps a running application or a pending launch of the same version.
// A false result tells the caller to refresh the template and retry.
func (c cluster) reuseJob(ctx context.Context, path string, app application, revision string) (bool, error) {
	// Job status can still report a running pod just after its window closed.
	// Give the controller two seconds to report the exit before coalescing
	// this click. A new launch with no conflict never incurs this wait.
	confirmUntil := time.Now().Add(2 * time.Second)
	name := app.Metadata.Name
	for {
		job, err := c.readJob(ctx, path)
		if err != nil {
			return false, fmt.Errorf("check application %q: %w", name, err)
		}
		if job == nil {
			return false, nil
		}
		if job.Metadata.Labels[appKey] != name || job.Metadata.Annotations[revisionKey] == "" {
			return false, errors.New("Job name already in use outside the catalog")
		}
		uncounted := job.Status.UncountedTerminatedPods
		if job.Metadata.DeletionTimestamp != "" || job.Status.Terminating > 0 ||
			job.Status.Succeeded+job.Status.Failed > 0 || len(uncounted.Succeeded)+len(uncounted.Failed) > 0 {
			return false, nil
		}
		superseded := job.Status.Ready == 0 && job.Metadata.Annotations[revisionKey] != revision
		if !superseded && job.Status.Active == 0 && job.Status.Ready == 0 {
			return true, nil // A new launch has not acquired a pod yet.
		}
		confirmed := !time.Now().Before(confirmUntil)
		if superseded || confirmed {
			state, err := c.applicationState(ctx, job)
			if err != nil {
				return false, fmt.Errorf("confirm launch of %q: %w", name, err)
			}
			switch state {
			case exited:
				return false, nil
			case pending:
				if !superseded {
					return true, nil
				}
				if err := c.replacePending(ctx, path, app, job.Metadata.ResourceVersion); err != nil {
					return false, fmt.Errorf("replace superseded launch: %w", err)
				}
				return false, nil
			case running:
				if confirmed {
					return true, nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return false, fmt.Errorf("confirm existing launch: %w", ctx.Err())
		case <-time.After(jobPollInterval):
		}
	}
}

// podState distinguishes a replaceable launch from an active or exiting app.
type podState int

const (
	// pending means no application container has started.
	pending podState = iota
	// running keeps the current browser even across a template change.
	running
	// exited leaves cleanup to the Job controller.
	exited
)

// applicationState inspects only the pod of the observed single-pod Job.
// Job readiness can lag both startup and shutdown of the container.
func (c cluster) applicationState(ctx context.Context, job *jobState) (podState, error) {
	uid := job.Metadata.UID
	if uid == "" {
		return pending, errors.New("missing Job UID")
	}
	path := "/api/v1/namespaces/" + c.namespace + "/pods?labelSelector=" +
		url.QueryEscape("batch.kubernetes.io/controller-uid="+uid)
	response, err := c.request(ctx, http.MethodGet, path, nil)
	if err != nil {
		return pending, fmt.Errorf("list application pods: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return pending, fmt.Errorf("list application pods: HTTP %d", response.StatusCode)
	}
	var pods struct {
		// Items belong to this launch only, never its replacement.
		Items []struct {
			// Metadata records shutdown requests before termination.
			Metadata struct {
				// DeletionTimestamp marks a terminating pod.
				DeletionTimestamp string
			}
			// Status contains the application container's last reported state.
			Status struct {
				// Phase reports the final outcome once all containers exit.
				Phase string
				// ContainerStatuses excludes completed init containers.
				ContainerStatuses []struct {
					// State is the current state, excluding previous runs.
					State struct {
						// Running marks a started process even before readiness.
						Running *struct{}
						// Terminated records an exit, including a nonzero exit.
						Terminated *struct{}
					}
				}
			}
		}
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&pods); err != nil {
		return pending, fmt.Errorf("decode application pods: %w", err)
	}
	if len(pods.Items) == 0 {
		if job.Status.Active > 0 || job.Status.Ready > 0 {
			return exited, nil // The previously observed pod has disappeared.
		}
		return pending, nil
	}
	pod := pods.Items[0]
	if pod.Metadata.DeletionTimestamp != "" || pod.Status.Phase == "Succeeded" || pod.Status.Phase == "Failed" {
		return exited, nil
	}
	state := pending
	for _, container := range pod.Status.ContainerStatuses {
		if container.State.Running != nil {
			return running, nil
		}
		if container.State.Terminated != nil {
			state = exited
		}
	}
	return state, nil
}

// replacePending rechecks the template before retiring an obsolete launch.
func (c cluster) replacePending(ctx context.Context, path string, app application, version string) error {
	// A newer click may have won the name after the template changed.
	// Only the current template can retire a different pending launch.
	current, err := c.list(ctx)
	if err != nil {
		return fmt.Errorf("recheck template before cancellation: %w", err)
	}
	if !bytes.Equal(current[app.Metadata.Name].Template, app.Template) {
		return nil
	}
	// A status change (including becoming ready) invalidates the precondition.
	if version == "" {
		return errors.New("missing Job resource version")
	}
	options, err := json.Marshal(map[string]any{
		"propagationPolicy": "Foreground",
		"preconditions":     map[string]string{"resourceVersion": version},
	})
	if err != nil {
		return fmt.Errorf("encode Job deletion: %w", err)
	}
	response, err := c.request(ctx, http.MethodDelete, path, bytes.NewReader(options))
	if err != nil {
		return fmt.Errorf("retire pending Job: %w", err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK, http.StatusAccepted, http.StatusNotFound, http.StatusConflict:
		return nil
	default:
		return fmt.Errorf("retire pending Job: HTTP %d", response.StatusCode)
	}
}
