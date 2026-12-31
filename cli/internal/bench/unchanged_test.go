package bench

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"modelpuddle.com/puddle/internal/agent"
	"modelpuddle.com/puddle/internal/harness"
	"modelpuddle.com/puddle/internal/ollama"
)

// unchanged holds, for every harness version, the SHA-256 of its config file and of
// everything a model is sent in one short scripted run of abc-001 with it: system prompt,
// tool list with its descriptions, options, tool results and nudges, byte for byte. A
// version without bench rules gets a plain play turn. The values come from the code
// before puddle work --brief existed. A released version never changes: a difference here
// means that results on the board no longer compare. A new version gets a new line.
var unchanged = []struct{ version, config, requests string }{
	{"0.1.0-dev", "2f93dd2cb05d54ced39e2c6ae9ee9f7198c533acdd757428a225360b33b1abf3", "2520360ae44e17f37d22655aa60cb4365c057c57932f36dba7f366a19941d20e"},
	{"0.1.1-dev", "aecdee039a45f39f4fc98615ddc573b47566dfb2e7c80cd2e3e6caea7a1e96ac", "7f813969e8236fba7305c76b5b22199df22f557fdde4a227a4a8584dd4336ce5"},
	{"0.1.2-dev", "b66332d846394fa3252bcd9269a49556f0ab47020cddd60bfa90734330400ab2", "7f813969e8236fba7305c76b5b22199df22f557fdde4a227a4a8584dd4336ce5"},
	{"0.1.3-dev", "cfcbee5e1860aeec633ae297183bec4082b63d1c224111a9f6c6de071aa1834f", "7f813969e8236fba7305c76b5b22199df22f557fdde4a227a4a8584dd4336ce5"},
	{"0.2.0-dev", "020015200887c6cd8ea6d71d206b4aafa21bc109a88fa841815c44f53237393e", "2a23d9de32d43f8e309673e644d1a23ec1b77d6cb3870e392eb2d4afbdafd780"},
	{"0.2.1-dev", "2fdd41edff17ebf30346572bd0effb54a35c364cd861a8f41dfc2b066b598640", "b420a61db437e3e08f04c6215992f8f4235806b00176dcc8d9f4cbb88afd0510"},
	{"0.2.2-dev", "33e234bb8152795d8fa3d6d4060bde0f3a106147eecd20b501a618c07fcd9f13", "f7af2d343c952cc6c4afaa5ec5ff5affc7830786057f68d7cd061d46679a98e2"},
	{"0.2.3-dev", "70cbda1a6d0f0356c5a57499542e082708d047aa928fbaeb6012415420460fac", "1e840de2644bf1fec11adff3309f296caa83915d272a163c0e8bbcbcd0c146ed"},
	{"0.2.4-dev", "1a7f30db454457b30b42207c9fcfc8f53f3a28a6f75788a5827facea7df0ad85", "1e840de2644bf1fec11adff3309f296caa83915d272a163c0e8bbcbcd0c146ed"},
	{"0.2.5-dev", "17354ed7450dbc89ee3df49f57194d541e4a3d8df89a109c768d2976a7771018", "1e840de2644bf1fec11adff3309f296caa83915d272a163c0e8bbcbcd0c146ed"},
	{"0.3.0-dev", "59afe4b0c4fd1c1d3291aaa06f0306091f36866d1089a00c0935197e8a782f4e", "a39518bf4305063501e2f3d4be44578a2909007c47a4ba6ad4a38dd6e6892762"},
	{"0.3.1-dev", "04cf6aea85a9c57bd75d2f0e9c44bdd497eab3747c7b6d0bde2cca383ef1b253", "81366e6d567c8fe43efdd03d66155b9d26d7177aa604a0d395d1628d9b18121b"},
	{"0.3.2-dev", "0ff815557e495bd6609c531afcf4840dd3003502ce9bdb47dcddfaa31aa69564", "81366e6d567c8fe43efdd03d66155b9d26d7177aa604a0d395d1628d9b18121b"},
	{"0.3.3-dev", "a89eaf3a9d34eadb1fc550808f33dbad1abd2b2032dfac333fa5dd78bb6780fc", "81366e6d567c8fe43efdd03d66155b9d26d7177aa604a0d395d1628d9b18121b"},
	{"0.3.4-dev", "c3ca57c5ca4032a03319590d46c6363fa1716f061aaa957c0b0f1ed89d4a0426", "81366e6d567c8fe43efdd03d66155b9d26d7177aa604a0d395d1628d9b18121b"},
	{"0.3.5-dev", "d697711cff00bcc9cf923e45b9c1b8fcfdc697ec8754026f75268fe9d6d523fb", "0ff68abc92decc49186f3e9a9b5ef6d953e5507d4b164749c6d4969fb2ff56d7"},
	{"0.3.6-dev", "4700bdb9dd87c6a1ed38e838cf64eafcb0f96908d3c6b999118f43baad2ddc3e", "0ff68abc92decc49186f3e9a9b5ef6d953e5507d4b164749c6d4969fb2ff56d7"},
	{"0.3.7-dev", "c0f411d59260c23f9825ee6a40abab74adf95a7cd4f5df1831f11d60c46b8044", "0ff68abc92decc49186f3e9a9b5ef6d953e5507d4b164749c6d4969fb2ff56d7"},
	{"0.3.8-dev", "fff50844b825a47d7336b620bb1fcb77d2065f03e15f392fb9e935af435f0e84", "0ff68abc92decc49186f3e9a9b5ef6d953e5507d4b164749c6d4969fb2ff56d7"},
}

func TestBenchUnchanged(t *testing.T) {
	files, err := filepath.Glob("../harness/configs/*.json")
	if err != nil || len(files) != len(unchanged) {
		t.Errorf("%d harness configs, %d recorded here (%v)", len(files), len(unchanged), err)
	}
	for _, want := range unchanged {
		t.Run(want.version, func(t *testing.T) {
			b, err := os.ReadFile("../harness/configs/" + want.version + ".json")
			if err != nil {
				t.Fatal(err)
			}
			if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != want.config {
				t.Errorf("the config file changed: %x", sum)
			}
			if got, n := sentToTheModel(t, want.version); got != want.requests {
				t.Errorf("what the model is sent changed: %s (%d requests)", got, n)
			}
		})
	}
}

// sentToTheModel plays abc-001 with a scripted model that reads the file, fixes it and then
// stops without running the tests, and returns a hash of the requests as sent, and how many.
func sentToTheModel(t *testing.T, version string) (string, int) {
	fake := newFakeOllama(t, func(i int) string {
		return []string{readCall, fixCall, stopReply}[min(i, 3)-1]
	})
	sum, n := sha256.New(), 0
	engine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/chat" {
			b, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			sum.Write(b)
			n++
			r.Body = io.NopCloser(bytes.NewReader(b))
		}
		fake.Config.Handler.ServeHTTP(w, r)
	}))
	defer engine.Close()

	cfg, err := harness.ForChallenge(version, harness.Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	var a *agent.Agent
	if cfg.Bench != nil {
		var rules harness.BenchRules
		a, rules = benchAgentOn(t, engine.URL, version)
		_, err = Converse(context.Background(), a, minimal(t), rules)
	} else {
		var client *ollama.Client
		if client, err = ollama.New(engine.URL, "fake:latest", cfg); err != nil {
			t.Fatal(err)
		}
		if a, err = agent.New(loadABC(t), cfg, client, t.TempDir()); err != nil {
			t.Fatal(err)
		}
		err = a.Turn(context.Background(), "Fix the bug.")
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.End("done"); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(sum.Sum(nil)), n
}
