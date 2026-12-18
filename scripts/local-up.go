//go:build ignore

// Bootstrap and launch the local Compose stack: go run scripts/local-up.go.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	_, source, _, _ := runtime.Caller(0)
	if err := localUp(filepath.Dir(filepath.Dir(source))); err != nil {
		fmt.Fprintln(os.Stderr, "Local startup:", err)
		os.Exit(1)
	}
}

func localUp(root string) error {
	for _, name := range []string{"git", "go", "docker"} {
		if _, err := exec.LookPath(name); err != nil {
			return fmt.Errorf("install %s before running make local-up", name)
		}
	}
	var major, minor int
	if _, err := fmt.Sscanf(runtime.Version(), "go%d.%d", &major, &minor); err != nil || major < 1 || major == 1 && minor < 27 {
		return errors.New("Go 1.27 or newer is required")
	}
	command := func(name string, args ...string) *exec.Cmd {
		cmd := exec.Command(name, args...)
		cmd.Dir = root
		return cmd
	}
	run := func(name string, args ...string) error {
		cmd := command(name, args...)
		cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
		return cmd.Run()
	}
	if err := run("docker", "compose", "version", "--short"); err != nil {
		return errors.New("install the Docker Compose plugin before running make local-up")
	}
	endpoint := os.Getenv("DOCKER_HOST")
	if endpoint == "" || os.Getenv("DOCKER_CONTEXT") != "" {
		out, err := command("docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}").Output()
		if err != nil {
			return errors.New("cannot inspect the current Docker context")
		}
		endpoint = strings.TrimSpace(string(out))
	}
	if !localEndpoint(endpoint) {
		return errors.New("make local-up requires a local Docker endpoint; select a local context or Docker host first")
	}
	if err := run("docker", "info", "--format", "{{.ServerVersion}}"); err != nil {
		return errors.New("start Docker and ensure your user can access its daemon")
	}
	status, err := command("git", "submodule", "status").Output()
	if err != nil {
		return errors.New("run from a complete Razzie Cloud Git checkout")
	}
	var missing []string
	for _, line := range strings.Split(string(status), "\n") {
		if strings.HasPrefix(line, "-") {
			fields := strings.Fields(line[1:])
			if len(fields) < 2 {
				return errors.New("cannot read missing submodule paths")
			}
			missing = append(missing, fields[1])
		}
	}
	if len(missing) > 0 {
		fmt.Println("Initializing missing submodules at their pinned commits…")
		args := append([]string{"submodule", "update", "--init", "--recursive", "--"}, missing...)
		if err := run("git", args...); err != nil {
			return errors.New("submodule initialization failed; check GitHub SSH access and that the pinned commits are published")
		}
	}
	if _, err := os.Stat(filepath.Join(root, "services", "collections", "go.mod")); err != nil {
		return errors.New("Collections checkout is incomplete: run git submodule update --init --recursive -- services/collections before retrying make local-up")
	}
	if _, err := os.Stat(filepath.Join(root, "services", "watchtower", "go.mod")); err != nil {
		return errors.New("Watchtower checkout is incomplete: run git submodule update --init --recursive -- services/watchtower before retrying make local-up")
	}
	if _, err := os.Stat(filepath.Join(root, "services", "userkv", "go.mod")); err != nil {
		return errors.New("UserKV checkout is incomplete: run git submodule update --init --recursive -- services/userkv before retrying make local-up")
	}
	created, err := prepareLocalEnv(root)
	if err != nil {
		return err
	}
	if created {
		fmt.Println("Created private .env with separate random development credentials.")
	} else {
		fmt.Println("Keeping existing .env and credentials.")
	}
	compose := []string{"compose", "--env-file", filepath.Join(root, ".env"), "-f", filepath.Join(root, "docker-compose.yml")}
	if err := run("docker", append(append([]string{}, compose...), "config", "--quiet")...); err != nil {
		return errors.New("Compose configuration is invalid; correct the reported settings in .env and retry (existing database passwords are never rotated)")
	}
	fmt.Println("Preparing development broker credentials for all current apps…")
	if err := run("go", "-C", filepath.Join(root, "services", "database-broker"), "run", "./scripts/prepare-dev-auth.go",
		"--policy", filepath.Join(root, "dev", "broker-clients.yml"),
		"--directory", filepath.Join(root, ".local", "broker-auth"),
		"--deployment-id", "razzie-cloud-development"); err != nil {
		return errors.New("broker credential preparation failed; startup stopped before creating containers")
	}
	if err := prepareWatchtowerToken(root); err != nil {
		return fmt.Errorf("prepare local Watchtower secrets: %w", err)
	}
	fmt.Println("Building and starting the local stack; the first build can take several minutes…")
	if err := run("docker", append(compose, "up", "--build", "--detach", "--wait", "--wait-timeout", "300")...); err != nil {
		_ = run("docker", append(compose, "ps")...)
		return errors.New("Compose startup failed; inspect docker compose logs <service>, then retry make local-up (volumes and credentials were preserved)")
	}
	fmt.Println("Local stack is ready. Open http://localhost:8080 (or your configured LOCAL_PORT).")
	fmt.Println("For first sign-in, find bootstrap.token_created with: docker compose logs access-gateway")
	return nil
}

func localEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch u.Scheme {
	case "unix", "npipe":
		return true
	case "tcp", "http", "https":
		ip := net.ParseIP(u.Hostname())
		return u.User == nil && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback())
	}
	return false
}

// Existing .env files may describe initialized databases: never rewrite them.
func prepareLocalEnv(root string) (bool, error) {
	path := filepath.Join(root, ".env")
	if info, err := os.Stat(path); err == nil {
		if !info.Mode().IsRegular() {
			return false, errors.New(".env must be a regular file")
		}
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, errors.New("cannot inspect .env")
	}
	template, err := os.ReadFile(filepath.Join(root, ".env.example"))
	if err != nil {
		return false, errors.New("cannot read .env.example")
	}
	values := map[string]string{}
	for key, size := range map[string]int{"POSTGRES_PASSWORD": 24, "VALKEY_PASSWORD": 24, "CHESS_BOT_TOKEN": 32, "S3_DEV_PASSWORD": 24} {
		value := os.Getenv(key)
		if value == "" {
			b := make([]byte, size)
			if _, err := rand.Read(b); err != nil {
				return false, errors.New("cannot generate local credentials")
			}
			value = hex.EncodeToString(b)
		}
		if strings.ContainsAny(value, "\r\n") {
			return false, fmt.Errorf("%s must be a single line", key)
		}
		if key == "POSTGRES_PASSWORD" || key == "VALKEY_PASSWORD" {
			if strings.IndexFunc(value, func(r rune) bool {
				return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~", r)
			}) >= 0 {
				return false, fmt.Errorf("%s must use URI-unreserved characters, as described in .env.example", key)
			}
		}
		if key == "CHESS_BOT_TOKEN" && len(value) < 32 {
			return false, errors.New("CHESS_BOT_TOKEN must contain at least 32 characters")
		}
		values[key] = "'" + strings.ReplaceAll(value, "'", "\\'") + "'"
	}
	if os.Getuid() > 0 {
		values["DEV_UID"] = strconv.Itoa(os.Getuid())
	}
	if os.Getgid() > 0 {
		values["DEV_GID"] = strconv.Itoa(os.Getgid())
	}
	lines := strings.Split(string(template), "\n")
	for i, line := range lines {
		key, _, ok := strings.Cut(line, "=")
		if value, found := values[key]; ok && found {
			lines[i] = key + "=" + value
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, errors.New("cannot create .env")
	}
	_, writeErr := io.WriteString(f, strings.Join(lines, "\n"))
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		return false, errors.New("cannot finish writing .env")
	}
	return true, nil
}

// Publish the token atomically so concurrent local starts use the same value.
func prepareWatchtowerToken(root string) error {
	if err := prepareWatchtowerSecret(root, "eligibility.token"); err != nil {
		return err
	}
	return prepareWatchtowerSecret(root, "telegram.key")
}

func prepareWatchtowerSecret(root, name string) error {
	dir := filepath.Join(root, ".local", "watchtower-auth")
	path := filepath.Join(dir, name)
	if raw, err := os.ReadFile(path); err == nil {
		token, err := hex.DecodeString(strings.TrimSpace(string(raw)))
		if err != nil || len(token) != 32 {
			return errors.New("existing Watchtower secret is invalid")
		}
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".eligibility-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return errors.Join(err, file.Close())
	}
	_, err = file.WriteString(hex.EncodeToString(raw[:]))
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	err = os.Link(file.Name(), path)
	if errors.Is(err, os.ErrExist) {
		return prepareWatchtowerSecret(root, name)
	}
	return err
}
