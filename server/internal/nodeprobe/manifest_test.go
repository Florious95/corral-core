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
	if m.SourceCommit != "1fa06f7478a4aa2caa8910e16ee548f5645317f4" || m.SourceTree != "a4d72f0950cfd079eb41dcd79c61220dc9208e32" {
		t.Fatalf("source=%s tree=%s", m.SourceCommit, m.SourceTree)
	}
	if m.Platform != "darwin/arm64" || m.Binary.SHA256 != "247654bc3381cab2d2e8350d5918c3384f8fe6e3b30eb039980282e295851e73" || m.Binary.Size != 961128 {
		t.Fatalf("binary=%+v platform=%s", m.Binary, m.Platform)
	}
	if m.PiExtension.SHA256 != "c28855ea4ac6f411044fb9a8066c2e5c3e5580197c1ae412e88d23d07467b714" || m.PiExtension.Size != 6844 {
		t.Fatalf("extension=%+v", m.PiExtension)
	}
	if len(m.Corpora) != 2 || m.Corpora[0].Path != "tools/nodeprobe/fixtures/titles.tsv" || m.Corpora[0].SHA256 != "962b7abf5e0fe3abdc1b8673e8a4109b1ce336fded97c21b815ff7e3b8d86429" || m.Corpora[1].Path != "tools/nodeprobe/fixtures/providers.tsv" || m.Corpora[1].SHA256 != "63d568d25c7f330db4f8f32623a99e21aebae7b114955cbe96dad2bc89c702ad" {
		t.Fatalf("corpora=%+v", m.Corpora)
	}
	if m.Corpora[0].BaseBlob != "1d514d0eb20b316230f56424c58e4c8ad80eef2a" || m.Corpora[1].BaseBlob != "78105f72551fe092f695a5a5325ac56d6efdd82b" {
		t.Fatalf("corpus blobs=%+v", m.Corpora)
	}
}
