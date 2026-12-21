package guirpc

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

// Own source-only deterministic control for the signed fixed-window byte invariant.
// Fresh synthetic HMAC key/state; no native session, credential, network or production.
func TestIssue85BodyTokenLengthIndependentOfPrefixOffset(t *testing.T) {
	h := &piWindowHistory{}
	location := piBodyLocation{End: 5_208_998, Extra: -1, Entry: nativeIdentity("same-fixed-native-item"), Index: 0}
	first := h.bodyToken(location)
	location.End = 49_947_599
	second := h.bodyToken(location)
	t.Logf("same_item=true prefix_end_a=%d prefix_end_b=%d token_bytes_a=%d token_bytes_b=%d", 5_208_998, 49_947_599, len(first), len(second))
	if len(first) != len(second) {
		t.Fatalf("fixed latest-window item body_ref length grows with old prefix: %d -> %d", len(first), len(second))
	}
}

func TestPiBodyLocationFixedWidthRoundTrip(t *testing.T) {
	h := &piWindowHistory{}
	width := 0
	for _, end := range []int64{0, 9, 10, 15, 16, 5_208_998, 49_947_599, math.MaxInt64} {
		t.Run(fmt.Sprint(end), func(t *testing.T) {
			location := piBodyLocation{End: end, Extra: -1, Entry: nativeIdentity("same-item"), Index: 3,
				Result: &piBodyLocation{End: end, Extra: -1, Entry: nativeIdentity("same-result"), Index: 2}}
			raw, err := json.Marshal(location)
			if err != nil {
				t.Fatal(err)
			}
			var fields struct {
				End    string `json:"end"`
				Result struct {
					End string `json:"end"`
				} `json:"result"`
			}
			if json.Unmarshal(raw, &fields) != nil || fields.End != fmt.Sprintf("%016x", end) || fields.Result.End != fields.End {
				t.Fatalf("canonical nested end encoding absent, offset=%d", end)
			}
			token := h.bodyToken(location)
			if width == 0 {
				width = len(token)
			}
			if len(token) != width {
				t.Fatalf("offset=%d token_bytes=%d expected=%d", end, len(token), width)
			}
			var decoded piBodyLocation
			if h.verifyToken("item", token, &decoded) != nil || !reflect.DeepEqual(location, decoded) {
				t.Fatalf("exact authenticated nested int64 round trip failed, offset=%d", end)
			}
		})
	}
	if _, err := json.Marshal(piBodyLocation{End: -1}); err == nil {
		t.Fatal("negative seek position encoded")
	}
}

func TestPiBodyLocationRejectsNoncanonicalAndUnauthenticated(t *testing.T) {
	h := &piWindowHistory{}
	for name, end := range map[string]any{
		"absent": nil, "short": "0", "long": "00000000000000000", "uppercase": "000000000000000A",
		"nonhex": "000000000000000g", "negative": "-000000000000001", "plus": "+000000000000001",
		"overflow": "8000000000000000", "uint64_max": "ffffffffffffffff", "numeric": 1,
	} {
		t.Run(name, func(t *testing.T) {
			fields := map[string]any{"extra": -1, "entry": "fixture", "index": 0}
			if end != nil {
				fields["end"] = end
			}
			var decoded piBodyLocation
			if h.verifyToken("item", h.signToken("item", fields), &decoded) == nil {
				t.Fatal("invalid location accepted")
			}
		})
	}
	unknown := map[string]any{"end": "0000000000000000", "extra": -1, "entry": "fixture", "index": 0, "unexpected": true}
	var decoded piBodyLocation
	if h.verifyToken("item", h.signToken("item", unknown), &decoded) == nil {
		t.Fatal("unknown locator field accepted")
	}
	badNested := map[string]any{"end": "0000000000000000", "extra": -1, "entry": "fixture", "index": 0,
		"result": map[string]any{"end": "8000000000000000", "extra": -1, "entry": "result", "index": 0}}
	if h.verifyToken("item", h.signToken("item", badNested), &decoded) == nil {
		t.Fatal("overflowed nested result accepted")
	}
	valid := h.bodyToken(piBodyLocation{End: 16, Extra: -1, Entry: "fixture"})
	otherView := &piWindowHistory{}
	otherView.secret[0] = 1 // A different fresh view's secret, not a production key.
	if otherView.verifyToken("item", valid, &decoded) == nil {
		t.Fatal("different view key accepted locator")
	}
	if h.verifyToken("chunk", valid, &decoded) == nil {
		t.Fatal("different HMAC domain accepted locator")
	}
	parts := strings.Split(valid, ".")
	replacement := byte('A')
	if parts[1][0] == replacement {
		replacement = 'B'
	}
	parts[1] = string(replacement) + parts[1][1:]
	if h.verifyToken("item", strings.Join(parts, "."), &decoded) == nil {
		t.Fatal("corrupted signature accepted")
	}
}
