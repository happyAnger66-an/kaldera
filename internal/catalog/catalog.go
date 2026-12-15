// Package catalog stores model catalog entries and parses model architectures
// from a HuggingFace config.json.
package catalog

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/r-infra/kaldera/internal/planner"
)

// Entry is one model in the catalog.
type Entry struct {
	ID         string            `json:"id" yaml:"id"`
	Name       string            `json:"name" yaml:"name"`
	ParamsB    float64           `json:"paramsB" yaml:"paramsB"`
	Topology   string            `json:"topology" yaml:"topology"`   // Dense | MoE
	Attention  string            `json:"attention" yaml:"attention"` // GQA | MHA | MLA
	ContextLen int               `json:"contextLen" yaml:"contextLen"`
	HiddenSize int               `json:"hiddenSize" yaml:"hiddenSize"`
	Desc       string            `json:"desc" yaml:"desc"`
	Deploy     DeployConfig      `json:"deploy" yaml:"deploy"`
	Arch       planner.ModelArch `json:"arch" yaml:"arch"`
}

// DeployConfig is the fixed deployment profile for a catalog model.
type DeployConfig struct {
	Engine            string  `json:"engine" yaml:"engine"`
	DType             string  `json:"dtype" yaml:"dtype"`
	WeightPath        string  `json:"weightPath" yaml:"weightPath"`
	GPUProduct        string  `json:"gpuProduct" yaml:"gpuProduct"`
	GPUMemGiB         float64 `json:"gpuMemGiB" yaml:"gpuMemGiB"`
	MaxContextLen     int     `json:"maxContextLen" yaml:"maxContextLen"`
	TargetConcurrency int     `json:"targetConcurrency" yaml:"targetConcurrency"`
}

// Catalog is the loaded model catalog.
type Catalog struct {
	Models []Entry `json:"models" yaml:"models"`
	byID   map[string]*Entry
}

// LoadFile reads a YAML catalog file.
func LoadFile(path string) (*Catalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read catalog %s: %w", path, err)
	}
	return Load(raw)
}

// Load parses YAML catalog bytes.
func Load(raw []byte) (*Catalog, error) {
	var c Catalog
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("parse catalog: %w", err)
	}
	c.byID = make(map[string]*Entry, len(c.Models))
	for i := range c.Models {
		m := &c.Models[i]
		if m.ID == "" {
			return nil, fmt.Errorf("model %q has empty id", m.Name)
		}
		c.byID[m.ID] = m
	}
	return &c, nil
}

// Get returns a model by id.
func (c *Catalog) Get(id string) (*Entry, bool) {
	e, ok := c.byID[id]
	return e, ok
}

// hfConfig mirrors the fields of a HuggingFace config.json that drive memory.
type hfConfig struct {
	NumHiddenLayers    int `json:"num_hidden_layers"`
	NumLayers          int `json:"num_layers"`
	HiddenSize         int `json:"hidden_size"`
	NumAttentionHeads  int `json:"num_attention_heads"`
	NumKeyValueHeads   int `json:"num_key_value_heads"`
	HeadDim            int `json:"head_dim"`
	KVLoraRank         int `json:"kv_lora_rank"`
	QKRopeHeadDim      int `json:"qk_rope_head_dim"`
	MaxPositionEmbedds int `json:"max_position_embeddings"`
	// text_config wraps LLM fields for VLM models (Qwen-VL, etc.).
	TextConfig *hfConfig `json:"text_config"`
}

// ParseConfigFile reads a HF config.json and returns the architecture.
// totalParams must be supplied by the caller (config.json does not carry it).
func ParseConfigFile(path string, totalParams int64) (planner.ModelArch, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return planner.ModelArch{}, err
	}
	return ParseConfig(raw, totalParams)
}

// ParseConfig parses HF config.json bytes into a ModelArch.
func ParseConfig(raw []byte, totalParams int64) (planner.ModelArch, error) {
	var c hfConfig
	if err := json.Unmarshal(raw, &c); err != nil {
		return planner.ModelArch{}, fmt.Errorf("parse config.json: %w", err)
	}
	if c.TextConfig != nil && c.TextConfig.HiddenSize > 0 {
		c = *c.TextConfig // VLM: use the language-model config
	}

	layers := c.NumHiddenLayers
	if layers == 0 {
		layers = c.NumLayers
	}
	a := planner.ModelArch{
		NumLayers:         layers,
		HiddenSize:        c.HiddenSize,
		NumAttentionHeads: c.NumAttentionHeads,
		NumKVHeads:        c.NumKeyValueHeads,
		HeadDim:           c.HeadDim,
		KVLoraRank:        c.KVLoraRank,
		QKRopeHeadDim:     c.QKRopeHeadDim,
		TotalParams:       totalParams,
	}
	if a.NumKVHeads == 0 {
		a.NumKVHeads = a.NumAttentionHeads // MHA: KV heads == attention heads
	}
	if a.NumLayers <= 0 || a.HiddenSize <= 0 {
		return planner.ModelArch{}, fmt.Errorf("config.json missing num_hidden_layers/hidden_size")
	}
	return a, nil
}

// ParseParams parses strings like "0.6B", "32B", "7b" into a parameter count.
func ParseParams(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	var mult float64 = 1
	switch {
	case strings.HasSuffix(s, "B"):
		mult = 1e9
		s = strings.TrimSuffix(s, "B")
	case strings.HasSuffix(s, "M"):
		mult = 1e6
		s = strings.TrimSuffix(s, "M")
	}
	var f float64
	if _, err := fmt.Sscanf(s, "%g", &f); err != nil {
		return 0, fmt.Errorf("parse params %q: %w", s, err)
	}
	return int64(f * mult), nil
}
