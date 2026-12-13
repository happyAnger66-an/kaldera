// Package catalog stores model catalog entries and parses model architectures
// from a HuggingFace config.json.
package catalog

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/r-infra/kaldera/internal/planner"
)

// Entry is one model in the catalog.
type Entry struct {
	Name   string            `json:"name"`
	URI    string            `json:"uri"`
	Arch   planner.ModelArch `json:"arch"`
	Source string            `json:"source,omitempty"` // e.g. "hf", "ms", "local"
}

// hfConfig mirrors the fields of a HuggingFace config.json that drive memory.
// Different model families name these differently; we read them all.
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
