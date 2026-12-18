//go:build ignore

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) (string, func() string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "checkout with spaces")
	bin := filepath.Join(t.TempDir(), "bin")
	for _, path := range []string{root, bin, filepath.Join(root, "services", "userkv"), filepath.Join(root, "services", "watchtower"), filepath.Join(root, "services", "collections")} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "services", "collections", "go.mod"), []byte("module fixture\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "services", "userkv", "go.mod"), []byte("module fixture\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "services", "watchtower", "go.mod"), []byte("module fixture\n"), 0644); err != nil {
		t.Fatal(err)
	}
	example := "# sample\nPOSTGRES_PASSWORD=replace-postgres\nVALKEY_PASSWORD=replace-valkey\nCHESS_BOT_TOKEN=replace-bot\nS3_DEV_PASSWORD=replace-s3\nDEV_UID=1000\nDEV_GID=1000\nLOCAL_PORT=8080\n"
	if err := os.WriteFile(filepath.Join(root, ".env.example"), []byte(example), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("UP_LOG", filepath.Join(root, "commands.log"))
	for _, key := range []string{"DOCKER_HOST", "DOCKER_CONTEXT", "POSTGRES_PASSWORD", "VALKEY_PASSWORD", "CHESS_BOT_TOKEN", "S3_DEV_PASSWORD", "FAKE_FAIL", "FAKE_ENDPOINT", "FAKE_MISSING"} {
		t.Setenv(key, "")
	}
	commands := map[string]string{
		"git": `#!/bin/sh
printf 'git %s\n' "$*" >> "$UP_LOG"
if [ "$1 $2" = 'submodule status' ]; then
  printf ' abc notes (heads/master)\n'
  if [ "$FAKE_MISSING" = yes ]; then printf '%s\n' '-def services/planner' '-abc services/devtools'; fi
fi
`,
		"go": `#!/bin/sh
printf 'go %s\n' "$*" >> "$UP_LOG"
[ "$FAKE_FAIL" != auth ] || exit 1
root="${2%/services/database-broker}"
/bin/mkdir -p "$root/.local/broker-auth"
printf fixture-token > "$root/.local/broker-auth/planner.token"
printf fixture-gomoku-token > "$root/.local/broker-auth/gomoku.token"
printf fixture-collections-token > "$root/.local/broker-auth/collections.token"
printf fixture-userkv-token > "$root/.local/broker-auth/userkv.token"
printf fixture-watchtower-token > "$root/.local/broker-auth/watchtower.token"
`,
		"docker": `#!/bin/sh
printf 'docker %s\n' "$*" >> "$UP_LOG"
if [ "$1" = context ]; then printf '%s\n' "${FAKE_ENDPOINT:-unix:///var/run/docker.sock}"; fi
if [ "$1 $2" = 'compose version' ]; then printf 'v2.39.1\n'; fi
if [ "$1" = info ]; then [ "$FAKE_FAIL" != daemon ] || exit 1; fi
for arg do
  if [ "$arg" = config ]; then [ "$FAKE_FAIL" != config ] || exit 1; fi
  if [ "$arg" = up ]; then
    [ -s "${UP_LOG%/commands.log}/.local/broker-auth/planner.token" ] || exit 99
    [ -s "${UP_LOG%/commands.log}/.local/broker-auth/gomoku.token" ] || exit 99
    [ -s "${UP_LOG%/commands.log}/.local/broker-auth/collections.token" ] || exit 99
    [ -s "${UP_LOG%/commands.log}/.local/broker-auth/userkv.token" ] || exit 99
    [ -s "${UP_LOG%/commands.log}/.local/broker-auth/watchtower.token" ] || exit 99
    [ -s "${UP_LOG%/commands.log}/.local/watchtower-auth/telegram.key" ] || exit 99
    [ -s "${UP_LOG%/commands.log}/.local/watchtower-auth/eligibility.token" ] || exit 99
    [ "$FAKE_FAIL" != up ] || exit 1
  fi
done
`,
	}
	for name, script := range commands {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	return root, func() string { data, _ := os.ReadFile(os.Getenv("UP_LOG")); return string(data) }
}

func TestLocalUpFreshAndExistingCheckout(t *testing.T) {
	root, log := fixture(t)
	t.Setenv("FAKE_MISSING", "yes")
	if err := localUp(root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "replace-") || !strings.Contains(string(data), "LOCAL_PORT=8080") {
		t.Fatal("first-run configuration was not filled")
	}
	info, _ := os.Stat(filepath.Join(root, ".env"))
	if info.Mode().Perm() != 0600 {
		t.Fatal("configuration is not private")
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, _ := strings.Cut(line, "=")
		if strings.HasSuffix(key, "PASSWORD") || key == "CHESS_BOT_TOKEN" {
			if len(value) < 48 || seen[value] {
				t.Fatal("credentials must be separate random values")
			}
			seen[value] = true
		}
	}
	commands := log()
	if !strings.Contains(commands, "git submodule update --init --recursive -- services/planner services/devtools\n") || strings.Contains(commands, "-- notes") {
		t.Fatal("must initialize missing components without changing initialized checkouts")
	}
	if strings.Index(commands, "go -C") > strings.Index(commands, " up --build --detach --wait --wait-timeout 300") || !strings.Contains(commands, " up --build --detach --wait --wait-timeout 300") {
		t.Fatal("credentials must precede Compose startup")
	}
	if err := localUp(root); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(root, ".env"))
	if string(data) != string(after) {
		t.Fatal("existing .env was changed")
	}
}

func TestLocalUpStopsBeforeContainersOnPreparationFailure(t *testing.T) {
	for _, failure := range []string{"daemon", "config", "auth"} {
		t.Run(failure, func(t *testing.T) {
			root, log := fixture(t)
			t.Setenv("FAKE_FAIL", failure)
			if err := localUp(root); err == nil {
				t.Fatal("failure was ignored")
			}
			if strings.Contains(log(), " up --build") {
				t.Fatal("containers started after failed preparation")
			}
		})
	}
}

func TestLocalUpRejectsRemoteDockerAndReportsStartupFailure(t *testing.T) {
	root, log := fixture(t)
	t.Setenv("DOCKER_HOST", "ssh://production.example")
	if err := localUp(root); err == nil || !strings.Contains(err.Error(), "local Docker") {
		t.Fatal("remote Docker endpoint accepted")
	}
	if strings.Contains(log(), "docker info") {
		t.Fatal("remote daemon contacted")
	}
	if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
		t.Fatal("configuration created before preflight completed")
	}
	t.Setenv("DOCKER_HOST", "")
	t.Setenv("FAKE_FAIL", "up")
	if err := localUp(root); err == nil || !strings.Contains(err.Error(), "logs <service>") {
		t.Fatal("startup failure lacks next step")
	}
	if !strings.Contains(log(), " ps\n") {
		t.Fatal("failed services were not reported")
	}
	before, _ := os.ReadFile(filepath.Join(root, ".env"))
	t.Setenv("FAKE_FAIL", "")
	if err := localUp(root); err != nil {
		t.Fatal("startup could not be retried", err)
	}
	after, _ := os.ReadFile(filepath.Join(root, ".env"))
	if string(before) != string(after) {
		t.Fatal("retry changed credentials")
	}
}

func TestLocalEnvPreservesSettingsAndExplicitCredentials(t *testing.T) {
	root, _ := fixture(t)
	t.Setenv("POSTGRES_PASSWORD", "chosen-postgres")
	t.Setenv("CHESS_BOT_TOKEN", "a-long-local-token-with-$-and-'quotes'")
	created, err := prepareLocalEnv(root)
	if err != nil || !created {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, ".env"))
	if !strings.Contains(string(data), "POSTGRES_PASSWORD='chosen-postgres'") || !strings.Contains(string(data), "CHESS_BOT_TOKEN='a-long-local-token-with-$-and-\\'quotes\\''") {
		t.Fatal("explicit credential overrides not retained")
	}
	existing := "# operator settings\nPOSTGRES_PASSWORD=unchanged\nLOCAL_PORT=8888\nCUSTOM='keep me'\n"
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte(existing), 0600); err != nil {
		t.Fatal(err)
	}
	created, err = prepareLocalEnv(root)
	data, _ = os.ReadFile(filepath.Join(root, ".env"))
	if err != nil || created || string(data) != existing {
		t.Fatal("existing settings were rewritten")
	}
}

func TestLocalEndpoint(t *testing.T) {
	for _, endpoint := range []string{"unix:///var/run/docker.sock", "npipe:////./pipe/docker_engine", "tcp://127.0.0.1:2375", "tcp://[::1]:2375", "https://localhost:2376"} {
		if !localEndpoint(endpoint) {
			t.Fatal("rejected local endpoint", endpoint)
		}
	}
	for _, endpoint := range []string{"ssh://host", "tcp://192.168.1.1:2375", "tcp://127.0.0.1.example:2375", "tcp://user@localhost:2375", ""} {
		if localEndpoint(endpoint) {
			t.Fatal("accepted remote endpoint", endpoint)
		}
	}
}

func TestLocalUpMissingCollections(t *testing.T) {
	root, log := fixture(t)
	if err := os.Remove(filepath.Join(root, "services", "collections", "go.mod")); err != nil {
		t.Fatal(err)
	}
	err := localUp(root)
	if err == nil || !strings.Contains(err.Error(), "git submodule update --init --recursive -- services/collections") {
		t.Fatal(err)
	}
	if strings.Contains(log(), " up ") {
		t.Fatal("started containers without app checkout")
	}
}

func TestLocalUpMissingWatchtower(t *testing.T) {
	root, log := fixture(t)
	if err := os.Remove(filepath.Join(root, "services", "watchtower", "go.mod")); err != nil {
		t.Fatal(err)
	}
	err := localUp(root)
	if err == nil || !strings.Contains(err.Error(), "git submodule update --init --recursive -- services/watchtower") {
		t.Fatal(err)
	}
	if strings.Contains(log(), " up ") {
		t.Fatal("started containers without app checkout")
	}
}

func TestLocalWatchtowerCredentialsAreKept(t *testing.T) {
	root := t.TempDir()
	if err := prepareWatchtowerToken(root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"eligibility.token", "telegram.key"} {
		key := filepath.Join(root, ".local", "watchtower-auth", name)
		before, err := os.ReadFile(key)
		if err != nil {
			t.Fatal(err)
		}
		if err := prepareWatchtowerToken(root); err != nil {
			t.Fatal(err)
		}
		after, err := os.ReadFile(key)
		if err != nil || string(after) != string(before) {
			t.Fatal("local identity changed", err)
		}
		info, err := os.Stat(key)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("local identity file permissions", err)
		}
	}
}
