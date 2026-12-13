package catalog

import "testing"

const qwen3Config = `{
  "num_hidden_layers": 28,
  "hidden_size": 1024,
  "num_attention_heads": 16,
  "num_key_value_heads": 8,
  "head_dim": 128,
  "max_position_embeddings": 32768
}`

const deepseekMLAConfig = `{
  "num_hidden_layers": 61,
  "hidden_size": 7168,
  "num_attention_heads": 128,
  "num_key_value_heads": 128,
  "kv_lora_rank": 512,
  "qk_rope_head_dim": 64
}`

const vlmConfig = `{
  "text_config": {
    "num_hidden_layers": 36,
    "hidden_size": 2048,
    "num_attention_heads": 16,
    "num_key_value_heads": 2
  }
}`

func TestParseGQA(t *testing.T) {
	a, err := ParseConfig([]byte(qwen3Config), 600_000_000)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if a.NumLayers != 28 || a.HiddenSize != 1024 || a.NumAttentionHeads != 16 || a.NumKVHeads != 8 {
		t.Fatalf("arch = %+v", a)
	}
	if a.IsMLA() {
		t.Fatal("GQA model should not be MLA")
	}
}

func TestParseMLA(t *testing.T) {
	a, err := ParseConfig([]byte(deepseekMLAConfig), 671_000_000_000)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if !a.IsMLA() {
		t.Fatal("expected MLA for kv_lora_rank > 0")
	}
	if a.KVLoraRank != 512 || a.QKRopeHeadDim != 64 {
		t.Fatalf("MLA fields = %+v", a)
	}
}

func TestParseVLMTextConfig(t *testing.T) {
	a, err := ParseConfig([]byte(vlmConfig), 8_000_000_000)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if a.NumLayers != 36 || a.HiddenSize != 2048 || a.NumKVHeads != 2 {
		t.Fatalf("VLM text_config arch = %+v", a)
	}
}

func TestParseMHADefaultsKVHeads(t *testing.T) {
	cfg := `{"num_hidden_layers": 4, "hidden_size": 256, "num_attention_heads": 8}`
	a, err := ParseConfig([]byte(cfg), 100_000_000)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if a.NumKVHeads != 8 {
		t.Fatalf("MHA should default KV heads to attention heads, got %d", a.NumKVHeads)
	}
}

func TestParseParams(t *testing.T) {
	for in, want := range map[string]int64{
		"0.6B": 600_000_000,
		"32B":  32_000_000_000,
		"7b":   7_000_000_000,
		"500M": 500_000_000,
	} {
		got, err := ParseParams(in)
		if err != nil || got != want {
			t.Fatalf("ParseParams(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
}
