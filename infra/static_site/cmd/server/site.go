package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

// sites is the fixed set of hostnames allowed to serve traffic.
type sites map[string]*site

// allowHost limits certificate issuance to the same names that serve files.
func (hosts sites) allowHost(_ context.Context, host string) error {
	if hosts[host] == nil {
		return errors.New("unknown site")
	}
	return nil
}

// ServeHTTP redirects known hosts and resolves one content object per HTTPS request.
func (hosts sites) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)
	if r.TLS == nil {
		host = strings.TrimSuffix(host, ":80")
	} else {
		host = strings.TrimSuffix(host, ":443")
	}
	site := hosts[host]
	if site == nil || (r.TLS != nil && r.TLS.ServerName != "" && !strings.EqualFold(host, r.TLS.ServerName)) {
		http.Error(w, "unknown host", http.StatusMisdirectedRequest)
		return
	}
	if r.TLS == nil || site.redirect != "" {
		if site.redirect != "" {
			host = site.redirect
		}
		target := url.URL{Scheme: "https", Host: host, Path: r.URL.Path, RawPath: r.URL.RawPath, RawQuery: r.URL.RawQuery, ForceQuery: r.URL.ForceQuery}
		http.Redirect(w, r, target.String(), http.StatusMovedPermanently)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/")
	if key == "" || strings.HasSuffix(key, "/") {
		key += "index.html"
	}
	if key == "." || !fs.ValidPath(key) || strings.ContainsAny(key, "\\\x00") {
		http.NotFound(w, r)
		return
	}
	prefix := site.active.Load()
	if prefix == nil {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "site unavailable", http.StatusServiceUnavailable)
		return
	}
	key = *prefix + key
	s := site.store
	if file := site.files.get(key); file != nil {
		copyHeaders(w, file.header)
		if r.Method == http.MethodGet {
			if _, err := w.Write(file.body); err != nil {
				panic(http.ErrAbortHandler)
			}
		}
		return
	}
	bucket := &s.buckets.Content
	if r.Method == http.MethodHead {
		obj, err := s.client.HeadObject(r.Context(), &s3.HeadObjectInput{Bucket: bucket, Key: &key})
		if err != nil {
			objectError(w, r, err)
			return
		}
		copyHeaders(w, headers(key, obj.ContentType, obj.ContentLength, obj.CacheControl, obj.ContentEncoding))
		return
	}
	obj, err := s.client.GetObject(r.Context(), &s3.GetObjectInput{Bucket: bucket, Key: &key})
	if err != nil {
		objectError(w, r, err)
		return
	}
	defer obj.Body.Close()
	header := headers(key, obj.ContentType, obj.ContentLength, obj.CacheControl, obj.ContentEncoding)
	copyHeaders(w, header)
	if !site.files.cacheable(obj.ContentLength, header.Get("Cache-Control")) {
		if _, err := io.Copy(w, obj.Body); err != nil {
			panic(http.ErrAbortHandler)
		}
		return
	}
	// Stream the first response while filling its bounded cache buffer.
	size := *obj.ContentLength
	body := bytes.NewBuffer(make([]byte, 0, size))
	n, err := io.Copy(io.MultiWriter(w, body), io.LimitReader(obj.Body, size+1))
	if err != nil || n != size {
		panic(http.ErrAbortHandler)
	}
	site.files.put(&cachedFile{key: key, header: header, body: body.Bytes()})
}

// objectError hides upstream error bodies, including object and credential details.
func objectError(w http.ResponseWriter, r *http.Request, err error) {
	var api smithy.APIError
	if missingKey(err) || (r.Method == http.MethodHead && errors.As(err, &api) && api.ErrorCode() == "NotFound") {
		http.NotFound(w, r)
		return
	}
	http.Error(w, "storage unavailable", http.StatusBadGateway)
}

// headers copies public representation metadata only.
func headers(key string, kind *string, length *int64, cache, encoding *string) http.Header {
	h := make(http.Header)
	if kind != nil {
		h.Set("Content-Type", *kind)
	} else if fallback := mime.TypeByExtension(path.Ext(key)); fallback != "" {
		h.Set("Content-Type", fallback)
	}
	if length != nil && *length >= 0 {
		h.Set("Content-Length", strconv.FormatInt(*length, 10))
	}
	if cache != nil {
		h.Set("Cache-Control", *cache)
	}
	if encoding != nil {
		h.Set("Content-Encoding", *encoding)
	}
	return h
}

// copyHeaders keeps per-request response changes separate from cached metadata.
func copyHeaders(w http.ResponseWriter, h http.Header) {
	for key, values := range h {
		w.Header().Set(key, values[0])
	}
}
