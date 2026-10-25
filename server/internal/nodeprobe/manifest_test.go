package nodeprobe

import (
	"encoding/json"
	"testing"
)

func TestAcceptedManifestPinsNSourceAndArtifacts(t *testing.T) {
	var m manifest
	if err := json.Unmarshal(manifestBytes, &m); err != nil {
		t.Fatal(err)
	}
	if m.SourceCommit != "23f2345da605d66cf85cefc9bd4b8d972d6bfb4c" || m.SourceTree != "a6f16f70cf5df927b744affc1414bc1f1e5689d7" {
		t.Fatalf("source=%s tree=%s", m.SourceCommit, m.SourceTree)
	}
	if m.Platform != "darwin/arm64" || m.Binary.SHA256 != "0b63b60c9f8e33d626699779fe29f0520d42b66a20f0cef9ddb62af47f9452ea" || m.Binary.Size != 880960 {
		t.Fatalf("binary=%+v platform=%s", m.Binary, m.Platform)
	}
	if m.PiExtension.SHA256 != "51ffcad3f68ac22330d98ba0240b81f41b210939709a91637c917e1555494c27" || m.PiExtension.Size != 3572 {
		t.Fatalf("extension=%+v", m.PiExtension)
	}
	if len(m.Corpora) != 2 || m.Corpora[0].Path != "tools/nodeprobe/fixtures/titles.tsv" || m.Corpora[0].SHA256 != "cff45d25492fdfe9689330c630c80bad20a1f27243e5aae1d93bc57de0a22b58" || m.Corpora[1].Path != "tools/nodeprobe/fixtures/providers.tsv" || m.Corpora[1].SHA256 != "66607ab304562ab7f114bf9593129c9cc788779abda8205abbafdc5144d5d486" {
		t.Fatalf("corpora=%+v", m.Corpora)
	}
}
