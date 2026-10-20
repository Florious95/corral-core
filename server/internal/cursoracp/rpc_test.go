package cursoracp

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// Developer-owned offline unit tests; independent test source is not consulted.
func TestMessageRoundTrip(t *testing.T) {
	for _, input := range []string{
		`{"jsonrpc":"2.0","id":0,"result":null}`,
		`{"jsonrpc":"2.0","id":"0","result":{}}`,
		`{"jsonrpc":"2.0","id":-1,"method":"session/request_permission","params":{}}`,
		`{"jsonrpc":"2.0","method":"session/update","params":{"text":"你好\\n世界"}}`,
		`{"jsonrpc":"2.0","method":"future/event","params":[]}`,
		`{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"Parse error"}}`,
		`{"jsonrpc":"2.0","id":4,"error":{"code":-32000,"message":"Authentication required"}}`,
	} {
		m, err := Decode([]byte(input))
		if err != nil {
			t.Errorf("valid message: %v", err)
			continue
		}
		encoded, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Decode(encoded); err != nil {
			t.Fatal(err)
		}
	}
	zero, err := Decode([]byte(`{"jsonrpc":"2.0","id":0,"result":null}`))
	if err != nil || zero.ID == nil || string(zero.Result) != "null" {
		t.Fatal("zero/null presence lost")
	}
	if _, err := Encode(Message{Method: "fixture", Params: json.RawMessage(`{"text":"<script>\n你好"}`)}); err != nil {
		t.Fatal(err)
	}
}

func TestRejectMalformedMessages(t *testing.T) {
	inputs := []string{
		`[]`, `null`, `42`, `{}`, `{"jsonrpc":"1.0","id":0,"result":null}`,
		`{"jsonrpc":"2.0","method":"x","Method":"shadow"}`,
		`{"jsonrpc":"2.0","method":"x","extra":null}`,
		`{"jsonrpc":"2.0","id":1,"error":{"code":1,"message":"x","extra":null}}`,
		`{"jsonrpc":"2.0","id":null,"result":null}`,
		`{"jsonrpc":"2.0","id":null,"method":"x"}`,
		`{"jsonrpc":"2.0","id":true,"result":null}`,
		`{"jsonrpc":"2.0","id":0.1,"result":null}`,
		`{"jsonrpc":"2.0","id":1e0,"result":null}`,
		`{"jsonrpc":"2.0","id":-0,"result":null}`,
		`{"jsonrpc":"2.0","id":9223372036854775808,"result":null}`,
		`{"jsonrpc":"2.0","id":"","result":null}`,
		`{"jsonrpc":"2.0","id":"` + strings.Repeat("x", 129) + `","result":null}`,
		`{"jsonrpc":"2.0","id":0,"result":null,"error":{"code":1,"message":"bad"}}`,
		`{"jsonrpc":"2.0","result":null}`,
		`{"jsonrpc":"2.0","id":0,"method":"x","result":null}`,
		`{"jsonrpc":"2.0","method":""}`,
		`{"jsonrpc":"2.0","method":"x","params":null}`,
		`{"jsonrpc":"2.0","id":0,"error":null}`,
		`{"jsonrpc":"2.0","id":0,"error":{"code":"bad","message":"x"}}`,
		`{"jsonrpc":"2.0","id":0,"error":{"code":1.5,"message":"x"}}`,
		`{"jsonrpc":"2.0","id":0,"error":{"code":1}}`,
		`{"jsonrpc":"2.0","id":0,"id":1,"result":null}`,
		`{"jsonrpc":"2.0","method":"x","params":{"a":1,"\u0061":2}}`,
		`{"jsonrpc":"2.0","method":"x","params":{"a":[{"x":1,"x":2}]}}`,
		`{"jsonrpc":"2.0","method":"x"} {}`,
		`{"jsonrpc":"2.0","id":0,"result":NaN}`,
		"{\"jsonrpc\":\"2.0\",\"method\":\"\xff\"}",
		`{"jsonrpc":"2.0","method":"x","params":{"x":` + strings.Repeat("[", 130) + `0` + strings.Repeat("]", 130) + `}}`,
	}
	for i, input := range inputs {
		if _, err := Decode([]byte(input)); !errors.Is(err, ErrInvalidMessage) {
			t.Errorf("invalid input %d: %v", i, err)
		}
	}
}

func TestEnvelopeRetainsUnknownFields(t *testing.T) {
	input := []byte(`{"jsonrpc":"2.0","method":"future/event","params":{"new":true,"_meta":{"v":2}}}`)
	e, err := decodeEnvelope(input)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(e.Params, &fields); err != nil || fields["_meta"] == nil {
		t.Fatal("future source field lost")
	}
}

func TestRPCErrorDoesNotDiscloseData(t *testing.T) {
	e := &RPCError{Code: -32000, Message: "secret-token", Data: json.RawMessage(`"secret-token"`)}
	if strings.Contains(e.Error(), "secret-token") {
		t.Fatal("error string disclosed raw native data")
	}
}
