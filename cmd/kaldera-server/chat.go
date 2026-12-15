package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

// chatProxy points the chat UI at an OpenAI-compatible endpoint (the Kthena
// router) so the browser never crosses origins, and discovers routable models
// from the cluster's ModelRoute objects when a client is available.
type chatProxy struct {
	// base is e.g. http://127.0.0.1:30093 (a tunnel to the Kthena router).
	base   string
	client *http.Client
	// dyn lists ModelRoutes for the model dropdown; nil in offline mode.
	dyn dynamic.Interface
	// staticModels is the fallback when no cluster client is configured.
	staticModels []string
}

var modelRouteGVR = schema.GroupVersionResource{
	Group:    "networking.serving.volcano.sh",
	Version:  "v1alpha1",
	Resource: "modelroutes",
}

func newChatProxy(base string, dyn dynamic.Interface) *chatProxy {
	base = strings.TrimRight(base, "/")
	return &chatProxy{
		base:   base,
		client: &http.Client{Timeout: 120 * time.Second},
		dyn:    dyn,
		staticModels: []string{
			"qwen3-0.6b",
		},
	}
}

// routeModels returns the modelName of every ModelRoute in the cluster.
func (c *chatProxy) routeModels() ([]string, error) {
	if c.dyn == nil {
		return nil, fmt.Errorf("no cluster client")
	}
	list, err := c.dyn.Resource(modelRouteGVR).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, r := range list.Items {
		if name, _, _ := unstructured.NestedString(r.Object, "spec", "modelName"); name != "" {
			out = append(out, name)
		}
	}
	return out, nil
}

// completionsHandler forwards the request body to the configured endpoint's
// /v1/chat/completions and streams the response back. The endpoint can be
// overridden per-request via the X-Chat-Endpoint header (or the endpoint is
// baked into the request URL path by the client).
func (c *chatProxy) completionsHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	// Allow per-request endpoint override (for custom SMG / external endpoints).
	target := c.base
	if ep := r.Header.Get("X-Chat-Endpoint"); ep != "" {
		target = strings.TrimRight(ep, "/")
	}
	url := target + "/v1/chat/completions"

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "endpoint unreachable: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	// Stream (or copy) the body back with the upstream status code.
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if fl, ok := w.(http.Flusher); ok {
		buf := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				if _, werr := w.Write(buf[:n]); werr != nil {
					return
				}
				fl.Flush()
			}
			if err != nil {
				return
			}
		}
	}
	_, _ = io.Copy(w, resp.Body)
}

// modelsHandler lists chat-capable models. When the client provides a custom
// endpoint via X-Chat-Endpoint, we proxy to that endpoint's /v1/models;
// otherwise we return the cluster's ModelRoute modelNames (or static fallback).
func (c *chatProxy) modelsHandler(w http.ResponseWriter, r *http.Request) {
	if ep := r.Header.Get("X-Chat-Endpoint"); ep != "" {
		target := strings.TrimRight(ep, "/") + "/v1/models"
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target, nil)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		resp, err := c.client.Do(req)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "endpoint unreachable: " + err.Error()})
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
		return
	}

	if models, err := c.routeModels(); err == nil && len(models) > 0 {
		writeJSON(w, http.StatusOK, map[string]any{"models": models, "source": "cluster"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": c.staticModels, "source": "static"})
}

// chatPageHandler serves the embedded chat UI at /chat.
func chatPageHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := io.WriteString(w, chatHTML); err != nil {
		log.Printf("chat page: %v", err)
	}
}
