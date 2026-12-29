package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

const usage = `secrets manages secrets, and gives them to a command without a print.

  secrets                                 Open the Keychain secrets
  secrets keys SOURCE                     Show the key names of a source
  secrets run NAME=SOURCE/KEY... -- CMD   Run CMD with the secrets in its environment
  secrets pg APP -- CMD                   Run CMD (psql, pg_dump) on the database of an app
  secrets hook                            Refuse a Claude Code command that reads a secret

Sources:
  gcp:SECRET       A JSON secret in Secret Manager. SECRETS_GCP_PROJECT sets the project
  sops:FILE        A SOPS file, such as sops:secrets/discord.sops.json
  keychain:        The Keychain secrets

The output of CMD shows [REDACTED] in place of each secret. Do not put a
secret in the arguments of CMD: read it from the environment.

Examples:
  secrets pg tasks -- psql -c 'select count(*) from tasks.items'
  secrets run TASKS_TOKEN=gcp:tasks-owner/TASKS_OWNER_TOKEN -- tasks next
`

// load returns all the keys of a source.
func load(source string) (map[string]string, error) {
	kind, name, _ := strings.Cut(source, ":")
	var cmd *exec.Cmd
	switch kind {
	case "keychain":
		return loadSecrets()
	case "gcp":
		project := os.Getenv("SECRETS_GCP_PROJECT")
		if project == "" {
			project = "mklv-infrastructure"
		}
		cmd = exec.Command("gcloud", "secrets", "versions", "access", "latest", "--secret", name, "--project", project)
	case "sops":
		cmd = exec.Command("sops", "decrypt", "--output-type", "json", name)
	default:
		return nil, fmt.Errorf("unknown source %q: use gcp:, sops: or keychain:", source)
	}
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", source, err)
	}
	return parse(source, out)
}

// parse never puts a part of the input in an error.
func parse(source string, data []byte) (map[string]string, error) {
	raw := map[string]any{}
	if json.Unmarshal(data, &raw) != nil {
		return nil, fmt.Errorf("%s is not a JSON object", source)
	}
	secrets := make(map[string]string, len(raw))
	for key, value := range raw {
		if s, ok := value.(string); ok {
			secrets[key] = s
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("%s has a bad value for %s", source, key)
		}
		secrets[key] = string(encoded)
	}
	return secrets, nil
}

// splitCommand divides the arguments at the first "--".
func splitCommand(args []string) (before, command []string, err error) {
	for i, arg := range args {
		if arg == "--" && i+1 < len(args) {
			return args[:i], args[i+1:], nil
		}
	}
	return nil, nil, errors.New("put -- and a command at the end")
}

// resolve reads NAME=SOURCE/KEY arguments. It reads each source one time.
func resolve(specs []string, load func(string) (map[string]string, error)) (env, values []string, err error) {
	sources := map[string]map[string]string{}
	for _, spec := range specs {
		name, ref, ok := strings.Cut(spec, "=")
		at := strings.LastIndex(ref, "/")
		if rest, found := strings.CutPrefix(ref, "keychain:"); found && at < 0 {
			ref, at = "keychain:/"+rest, len("keychain:")
		}
		if !ok || name == "" || at < 0 || at == len(ref)-1 {
			return nil, nil, fmt.Errorf("argument %d is not NAME=SOURCE/KEY", len(env)+1)
		}
		source, key := ref[:at], ref[at+1:]
		if sources[source] == nil {
			if sources[source], err = load(source); err != nil {
				return nil, nil, err
			}
			// A command can also print a key that the user did not ask for.
			for _, value := range sources[source] {
				values = append(values, value)
			}
		}
		value, found := sources[source][key]
		if !found {
			return nil, nil, fmt.Errorf("%s has no key %s: it has %s", source, key, strings.Join(sortedKeys(sources[source]), ", "))
		}
		env = append(env, name+"="+value)
	}
	if len(env) == 0 {
		return nil, nil, errors.New("name one secret or more, as NAME=SOURCE/KEY")
	}
	return env, values, nil
}

// pgEnv turns a database URL into the variables that libpq reads.
func pgEnv(databaseURL string) ([]string, error) {
	u, err := url.Parse(databaseURL)
	if err != nil || u.User == nil || u.Hostname() == "" {
		return nil, errors.New("the database URL is not valid")
	}
	password, _ := u.User.Password()
	env := []string{
		"PGHOST=" + u.Hostname(),
		"PGUSER=" + u.User.Username(),
		"PGPASSWORD=" + password,
		"PGDATABASE=" + strings.TrimPrefix(u.Path, "/"),
	}
	if port := u.Port(); port != "" {
		env = append(env, "PGPORT="+port)
	}
	if options := u.Query().Get("options"); options != "" {
		env = append(env, "PGOPTIONS="+options)
	}
	if mode := u.Query().Get("sslmode"); mode != "" {
		env = append(env, "PGSSLMODE="+mode)
	}
	return env, nil
}

// run starts the command and returns its exit code.
func run(command, env, values []string, stdout, stderr io.Writer) (int, error) {
	secrets := forms(values)
	out := &redactor{out: stdout, secrets: secrets}
	errOut := &redactor{out: stderr, secrets: secrets}
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, errOut
	// The terminal sends Ctrl+C to the command too, and the command decides.
	// signal.Ignore is wrong here: the command inherits an ignored signal.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt, syscall.SIGQUIT)
	err := cmd.Run()
	if flushErr := errors.Join(out.Flush(), errOut.Flush()); flushErr != nil {
		return 1, flushErr
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if code := exit.ExitCode(); code >= 0 {
			return code, nil
		}
		return 1, nil
	}
	if err != nil {
		return 1, fmt.Errorf("cannot start %s: %w", command[0], errors.Unwrap(err))
	}
	return 0, nil
}

func command(args []string) (int, error) {
	switch args[0] {
	case "keys":
		if len(args) != 2 {
			return 2, errors.New("name one source")
		}
		secrets, err := load(args[1])
		if err != nil {
			return 1, err
		}
		for _, key := range sortedKeys(secrets) {
			fmt.Println(key)
		}
		return 0, nil
	case "run":
		specs, child, err := splitCommand(args[1:])
		if err != nil {
			return 2, err
		}
		env, values, err := resolve(specs, load)
		if err != nil {
			return 1, err
		}
		return run(child, env, values, os.Stdout, os.Stderr)
	case "pg":
		app, child, err := splitCommand(args[1:])
		if err != nil {
			return 2, err
		}
		if len(app) != 1 {
			return 2, errors.New("name one app before --")
		}
		env, values, err := resolve([]string{"URL=gcp:" + app[0] + "-config/DATABASE_URL_SESSION"}, load)
		if err != nil {
			return 1, err
		}
		if env, err = pgEnv(strings.TrimPrefix(env[0], "URL=")); err != nil {
			return 1, err
		}
		return run(child, env, values, os.Stdout, os.Stderr)
	case "hook":
		return hook(os.Stdin, os.Stderr)
	case "help", "--help", "-h":
		fmt.Print(usage)
		return 0, nil
	default:
		return 2, fmt.Errorf("unknown command %q\n\n%s", args[0], usage)
	}
}
