// Command kaldera-server serves the Kaldera REST API and UI.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"

	"github.com/r-infra/kaldera/api/v1alpha1"
	"github.com/r-infra/kaldera/internal/catalog"
	"github.com/r-infra/kaldera/internal/cluster"
	"github.com/r-infra/kaldera/internal/deploy"
	"github.com/r-infra/kaldera/internal/planner"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/yaml"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	uiDir := flag.String("ui-dir", "ui/dist", "directory of the built UI (empty to disable)")
	docsDir := flag.String("docs-dir", "docs", "directory of docs (architecture.html etc), empty to disable")
	routerURL := flag.String("router-url", "http://127.0.0.1:30093", "Kthena router base URL for the chat proxy")
	kubeconfig := flag.String("kubeconfig", "", "path to kubeconfig for reading cluster model routes (optional)")
	catalogFile := flag.String("catalog", "deploy/catalog/models.yaml", "path to model catalog YAML")
	flag.Parse()

	// Model catalog
	cat, err := catalog.LoadFile(*catalogFile)
	if err != nil {
		log.Printf("catalog: %v (catalog API disabled)", err)
	} else {
		log.Printf("catalog: loaded %d models from %s", len(cat.Models), *catalogFile)
	}

	var dyn dynamic.Interface
	var kube kubernetes.Interface
	if *kubeconfig != "" {
		cfg, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
		if err != nil {
			log.Printf("kubeconfig: %v (cluster features disabled)", err)
		} else {
			if dc, err := dynamic.NewForConfig(cfg); err == nil {
				dyn = dc
			}
			if kc, err := kubernetes.NewForConfig(cfg); err == nil {
				kube = kc
			}
			if dyn != nil && kube != nil {
				log.Printf("connected to cluster via %s", *kubeconfig)
			}
		}
	}

	// Cluster snapshot for the overview page; runs only when connected.
	var snap *cluster.Snapshotter
	if kube != nil {
		snap = cluster.NewSnapshotter(kube, dyn)
		go snap.Run(context.Background())
	}

	chat := newChatProxy(*routerURL, dyn)

	// Live InferenceDeployment list for the deployments page.
	var deployments *deploymentsHandler
	if dyn != nil {
		deployments = &deploymentsHandler{dyn: dyn}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /api/v1/catalog", func(w http.ResponseWriter, _ *http.Request) {
		if cat == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "catalog not loaded"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"models": cat.Models})
	})
	mux.HandleFunc("POST /api/v1/estimate", handleEstimate)
	mux.HandleFunc("POST /api/v1/plan", handlePlan)
	mux.HandleFunc("POST /api/v1/deployments/preview", handlePreview)
	mux.HandleFunc("GET /chat", chatPageHandler)
	mux.HandleFunc("GET /api/v1/chat/models", chat.modelsHandler)
	mux.HandleFunc("POST /api/v1/chat/completions", chat.completionsHandler)
	mux.HandleFunc("GET /api/v1/deployments", func(w http.ResponseWriter, _ *http.Request) {
		if deployments == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "no cluster configured"})
			return
		}
		deployments.list(w)
	})
	mux.HandleFunc("POST /api/v1/deployments", func(w http.ResponseWriter, r *http.Request) {
		if deployments == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "no cluster configured"})
			return
		}
		deployments.create(w, r)
	})
	if *docsDir != "" {
		mux.Handle("GET /docs/", http.StripPrefix("/docs/", http.FileServer(http.Dir(*docsDir))))
	}
	mux.HandleFunc("GET /api/v1/cluster/snapshot", func(w http.ResponseWriter, _ *http.Request) {
		if snap == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "no cluster configured (start with --kubeconfig)"})
			return
		}
		s, err := snap.Current()
		if s == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "snapshot not ready"})
			return
		}
		if err != nil {
			log.Printf("snapshot refresh error: %v", err)
		}
		writeJSON(w, http.StatusOK, s)
	})
	if *uiDir != "" {
		if _, err := os.Stat(filepath.Join(*uiDir, "index.html")); err != nil {
			log.Printf("UI disabled: %v", err)
		} else {
			mux.Handle("GET /", spaHandler(*uiDir))
			log.Printf("serving UI from %s", *uiDir)
		}
	}

	log.Printf("kaldera-server listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func handleEstimate(w http.ResponseWriter, r *http.Request) {
	var req planner.EstimateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	est, err := planner.EstimateMemory(req)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, est)
}

func handlePlan(w http.ResponseWriter, r *http.Request) {
	var req planner.LayoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	layouts, err := planner.EnumerateLayouts(req)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"layouts": layouts})
}

// handlePreview renders the Kthena objects an InferenceDeployment would produce,
// without touching the cluster. Accepts an InferenceDeployment as JSON or YAML.
func handlePreview(w http.ResponseWriter, r *http.Request) {
	var d v1alpha1.InferenceDeployment
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	objs, err := deploy.Render(&d)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	out := map[string]any{
		"modelServing": yamlDoc(objs.ModelServing),
		"modelServer":  yamlDoc(objs.ModelServer),
	}
	if objs.ModelRoute != nil {
		out["modelRoute"] = yamlDoc(objs.ModelRoute)
	}
	writeJSON(w, http.StatusOK, out)
}

func yamlDoc(m map[string]any) string {
	b, err := yaml.Marshal(m)
	if err != nil {
		return ""
	}
	return string(b)
}

// spaHandler serves static assets and falls back to index.html for client routes.
func spaHandler(dir string) http.Handler {
	fs := http.Dir(dir)
	fileServer := http.FileServer(fs)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean(r.URL.Path)
		if p != "/" {
			if f, err := fs.Open(p); err == nil {
				_ = f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
