package main

import (
	"bytes"
	"encoding/base64"
	"slices"
	"strings"
	"testing"
)

const testURL = "postgresql://app.ref:s3cretPassw0rd@db.example.com:5432/postgres?options=-csearch_path%3Dapp"

func TestRedactorHidesEachForm(t *testing.T) {
	key := "-----BEGIN KEY-----\nabcdefghijklmnop\n-----END KEY-----"
	values := []string{testURL, "p@ss/word+long", key, "5432"}
	input := strings.Join([]string{
		"args " + testURL, "only s3cretPassw0rd", "query p%40ss%2Fword%2Blong",
		"b64 " + base64.StdEncoding.EncodeToString([]byte("p@ss/word+long")),
		"line abcdefghijklmnop", "port 5432 stays", "ends with s3cretPa",
	}, "\n")
	for _, size := range []int{1, 3, 7, len(input)} {
		var out bytes.Buffer
		r := &redactor{out: &out, secrets: forms(values)}
		for chunk := range slices.Chunk([]byte(input), size) {
			if _, err := r.Write(chunk); err != nil {
				t.Fatal(err)
			}
		}
		if err := r.Flush(); err != nil {
			t.Fatal(err)
		}
		want := "args [REDACTED]\nonly [REDACTED]\nquery [REDACTED]\nb64 [REDACTED]\nline [REDACTED]\nport 5432 stays\nends with s3cretPa"
		if out.String() != want {
			t.Errorf("writes of %d bytes give\n%s", size, out.String())
		}
	}
}

func TestRedactorDoesNotHoldNormalText(t *testing.T) {
	var out bytes.Buffer
	r := &redactor{out: &out, secrets: forms([]string{"s3cretPassw0rd"})}
	if _, err := r.Write([]byte("password: ")); err != nil {
		t.Fatal(err)
	}
	if out.String() != "password: " {
		t.Errorf("a prompt waits: %q", out.String())
	}
}

func TestResolve(t *testing.T) {
	loads := 0
	load := func(source string) (map[string]string, error) {
		loads++
		return map[string]string{"A": "value-of-a", "B": source}, nil
	}
	env, values, err := resolve([]string{"X=gcp:app/A", "Y=gcp:app/B", "Z=sops:secrets/f.sops.json/A", "K=keychain:A"}, load)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"X=value-of-a", "Y=gcp:app", "Z=value-of-a", "K=value-of-a"}
	if !slices.Equal(env, want) || loads != 3 || len(values) != 6 {
		t.Errorf("got %v, %d loads, %d values", env, loads, len(values))
	}
	for _, bad := range []string{"", "X", "=gcp:app/A", "X=gcp:app", "X=gcp:app/", "X=gcp:app/C"} {
		if _, _, err := resolve([]string{bad}, load); err == nil {
			t.Errorf("%q is accepted", bad)
		} else if strings.Contains(err.Error(), "value-of-a") {
			t.Errorf("the error shows a secret: %v", err)
		}
	}
}

func TestPgEnv(t *testing.T) {
	env, err := pgEnv(testURL)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"PGHOST=db.example.com", "PGUSER=app.ref", "PGPASSWORD=s3cretPassw0rd", "PGDATABASE=postgres", "PGPORT=5432", "PGOPTIONS=-csearch_path=app"}
	if !slices.Equal(env, want) {
		t.Errorf("got %v", env)
	}
	if _, err := pgEnv("not a url s3cret"); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("bad URL: %v", err)
	}
}

func TestParseDoesNotShowTheInput(t *testing.T) {
	if _, err := parse("gcp:x", []byte("bare-secret-value")); err == nil || strings.Contains(err.Error(), "bare") {
		t.Errorf("got %v", err)
	}
	got, err := parse("sops:x", []byte(`{"A":"a","sops":{"v":1}}`))
	if err != nil || got["A"] != "a" || got["sops"] != `{"v":1}` {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestRunRedactsAndKeepsTheExitCode(t *testing.T) {
	var out, errOut bytes.Buffer
	code, err := run([]string{"sh", "-c", `echo "$TOKEN"; echo "e $TOKEN" >&2; exit 3`},
		[]string{"TOKEN=tokenvalue123"}, []string{"tokenvalue123"}, &out, &errOut)
	if err != nil || code != 3 || out.String() != "[REDACTED]\n" || errOut.String() != "e [REDACTED]\n" {
		t.Errorf("code %d, err %v, out %q, stderr %q", code, err, out.String(), errOut.String())
	}
	if code, err := run([]string{"/no/such/command"}, nil, nil, &out, &errOut); code == 0 || err == nil {
		t.Error("a missing command is a success")
	}
}

func TestHook(t *testing.T) {
	call := func(tool, command string) int {
		var out bytes.Buffer
		in := `{"tool_name":"` + tool + `","tool_input":{"command":` + command + `}}`
		code, err := hook(strings.NewReader(in), &out)
		if err != nil {
			t.Fatal(err)
		}
		if (code == 2) != (out.Len() > 0) {
			t.Errorf("code %d and message %q", code, out.String())
		}
		return code
	}
	for _, command := range []string{
		`"X=$(gcloud secrets versions access latest --secret a)"`,
		`"python3 -c \"run(['gcloud','secrets','versions','access'])\""`,
		`"sops -d f.json"`, `"cd x && sops decrypt f.json"`,
		`"security find-generic-password -w"`,
	} {
		if call("Bash", command) != 2 {
			t.Errorf("%s passes", command)
		}
	}
	for _, command := range []string{
		`"secrets pg tasks -- psql -c 'select 1'"`, `"gcloud secrets versions list a"`,
		`"sops edit f.json"`, `"git status"`,
	} {
		if call("Bash", command) != 0 {
			t.Errorf("%s is refused", command)
		}
	}
	if call("Write", `"gcloud secrets versions access"`) != 0 {
		t.Error("another tool is refused")
	}
}
