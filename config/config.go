// Package config reads and writes config.yaml, in the current user's
// configuration directory (connection history is personal, not tied to the
// binary's installation). No secret (password, API key secret, private key
// passphrase) is ever stored there — see SPEC.md §5 and §9.2.
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	AuthNone   = "none"
	AuthBasic  = "basic"
	AuthAPIKey = "api_key"
	AuthBearer = "bearer"
	AuthMTLS   = "mtls"

	// Protection levels of a cluster (Cluster.Protection, SPEC.md §5): what
	// happens to a request that writes — sent as is, sent once confirmed, or
	// refused. Reads are always sent.
	ProtectionNone     = "none"
	ProtectionConfirm  = "confirm"
	ProtectionReadOnly = "read_only"

	defaultTimeoutSeconds = 120
	fileName              = "config.yaml"
	queriesFilePrefix     = "queries_"
	queriesFileSuffix     = ".txt"
	variablesFilePrefix   = "variables_"
	variablesFileSuffix   = ".txt"
	historyFilePrefix     = "history_"
	historyFileSuffix     = ".jsonl"
	appDirName            = "termdevtools"
)

// defaultCertDir pre-fills both DefaultCADir and DefaultClientCertDir when
// config.yaml doesn't set them: the standard system-wide TLS certificate
// directory on RHEL/CentOS (this project's primary deployment target, see
// SPEC.md §1), so the certificate picker popup (ui/connect.go) has
// something sensible to browse out of the box. Only the picker: the form's
// CA/client-cert/client-key fields start empty, since a directory isn't a
// certificate file and loading one as such failed every new connection.
//
// Empty on any OS other than Linux: assuming this same RHEL-specific path
// also exists on Windows or macOS was a real bug — it doesn't, and pointing
// the certificate picker at it there produced a raw "directory not found"
// OS error instead of the friendlier "nothing configured" message an empty
// default already routes to (openCertPicker in ui/connect.go).
var defaultCertDir = certDirForOS(runtime.GOOS)

// certDirForOS is defaultCertDir's actual logic, factored out as a plain
// function of a goos string (rather than reading runtime.GOOS directly) so
// it can be tested for every target platform regardless of which one the
// tests happen to run on.
func certDirForOS(goos string) string {
	if goos == "linux" {
		return "/etc/pki/tls/certs"
	}
	return ""
}

// unsafeFilenameChars covers everything a URL can contain that a filename
// can't necessarily support (":", "/", spaces...) — replaced with "_" in
// QueriesPathForURL.
var unsafeFilenameChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// TLS groups a cluster's TLS options.
type TLS struct {
	Verify     bool   `yaml:"verify"`
	CAFile     string `yaml:"ca_file,omitempty"`
	ClientCert string `yaml:"client_cert,omitempty"`
	ClientKey  string `yaml:"client_key,omitempty"`
}

// Cluster describes a known connection, with no secret whatsoever. The URL
// serves as the identifier (no separate name: the URL is already the most
// explicit piece of information to recognize a cluster in the history).
type Cluster struct {
	URL string `yaml:"url"`
	// Protection is one of the Protection* levels, chosen in the connection
	// form; absent means ProtectionNone. Label, optional, names the cluster
	// in the banner a protected cluster gets ("PROD"). See SPEC.md §5 and
	// NormalizeProtection.
	Protection string `yaml:"protection,omitempty"`
	Label      string `yaml:"label,omitempty"`
	AuthType   string `yaml:"auth_type"`
	Username   string `yaml:"username,omitempty"`
	APIKeyID   string `yaml:"api_key_id,omitempty"`
	TLS        TLS    `yaml:"tls"`
	// Distribution ("elasticsearch" or "opensearch") and Version ("8.19")
	// override what is detected from the cluster's "GET /" at connection —
	// for a cluster hidden behind a proxy that masks it, or an OpenSearch in
	// compatibility mode whose reported version is fake. Both optional, never
	// written by the program itself. See SPEC.md §3.0 and §9.2.
	Distribution string `yaml:"distribution,omitempty"`
	Version      string `yaml:"version,omitempty"`
	// Proxy is how this cluster is reached: a proxy URL (http:// or
	// socks5://, without credentials — nothing secret is stored here),
	// "none" for a direct connection whatever the environment says, or
	// absent to let HTTPS_PROXY, HTTP_PROXY and NO_PROXY decide. Like the two
	// above, set by hand and never written by the program itself. See
	// SPEC.md §5 and §9.2.
	Proxy string `yaml:"proxy,omitempty"`
	// SecretEnv names an environment variable, SecretFile an absolute path
	// (or "~/..."), where the connection form reads this cluster's secret
	// instead of having it typed: the password, the API key secret or its
	// encoded form, the Bearer token or the client key's passphrase, whichever
	// AuthType asks for. Where the secret is, never the secret itself: set by
	// hand, never written by the program. See SPEC.md §5 and §9.2.
	SecretEnv  string `yaml:"secret_env,omitempty"`
	SecretFile string `yaml:"secret_file,omitempty"`
}

// Config is the full content of config.yaml.
type Config struct {
	DefaultTimeoutSeconds int    `yaml:"default_timeout_seconds"`
	DefaultCADir          string `yaml:"default_ca_dir,omitempty"`
	DefaultClientCertDir  string `yaml:"default_client_cert_dir,omitempty"`
	// Language selects the interface language: "en" (default) or "fr". See
	// the i18n package and SPEC.md §3.
	Language string `yaml:"language,omitempty"`
	// Mouse enables mouse support (click to focus/select). Off by default —
	// the zero value already is false, so an absent key naturally means
	// disabled, no defaulting logic needed unlike Language. Keyboard
	// navigation fully covers every mouse interaction (SPEC.md §3, §4);
	// leaving it off keeps the terminal's own native text
	// selection/copy/paste available, which EnableMouse(true) would
	// otherwise capture for the app instead.
	Mouse bool `yaml:"mouse,omitempty"`
	// History turns the query history on. On by default (set before
	// Unmarshal in Load); no omitempty, so an explicit false survives Save.
	History  bool      `yaml:"history"`
	Clusters []Cluster `yaml:"clusters"`

	path string `yaml:"-"`
}

// ExecutableDir returns the directory containing the termdevtools binary.
func ExecutableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		resolved = exe
	}
	return filepath.Dir(resolved), nil
}

// ConfigDir returns the current user's configuration directory
// (~/.config/termdevtools, or $XDG_CONFIG_HOME/termdevtools if that variable
// is set).
func ConfigDir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, appDirName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", appDirName), nil
}

// Path returns the expected path of config.yaml, inside ConfigDir().
func Path() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, fileName), nil
}

// QueriesPathForURL returns the path to the personal save of the editor
// content for the cluster at url: one file per cluster, per user (Ctrl+S and
// automatic save on program exit, see SPEC.md §3.2 and §9.1), next to
// config.yaml. Characters not compatible with a filename are replaced with
// "_"; two distinct URLs similar enough to produce the same name after this
// normalization would (rarely) share the same file — an accepted limitation
// to keep filenames simple and readable.
func QueriesPathForURL(url string) (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	safe := unsafeFilenameChars.ReplaceAllString(url, "_")
	return filepath.Join(dir, queriesFilePrefix+safe+queriesFileSuffix), nil
}

// VariablesPathForURL returns the path to the personal store of reusable
// `${name}` variables (SPEC.md §7 backlog #4) for the cluster at url — same
// one-file-per-cluster-per-user scheme, same filename sanitization, as
// QueriesPathForURL, just a different prefix.
func VariablesPathForURL(url string) (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	safe := unsafeFilenameChars.ReplaceAllString(url, "_")
	return filepath.Join(dir, variablesFilePrefix+safe+variablesFileSuffix), nil
}

// HistoryPathForURL returns the path to the query history of the cluster at
// url — same one-file-per-cluster-per-user scheme and filename sanitization
// as QueriesPathForURL, just a different prefix and suffix.
func HistoryPathForURL(url string) (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	safe := unsafeFilenameChars.ReplaceAllString(url, "_")
	return filepath.Join(dir, historyFilePrefix+safe+historyFileSuffix), nil
}

// Load reads config.yaml. If the file doesn't exist yet (first launch), an
// empty configuration with default values is returned with no error, and a
// commented config.yaml documenting every setting (see
// writeDefaultConfigFile) is created so it can be discovered and edited. If
// it does exist but predates one or more settings (e.g. saved by an older
// version of the program, or hand-edited down to just a couple of keys),
// the missing ones are appended the same way (backfillMissingSettings) —
// existing keys and values are never touched.
func Load() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, fmt.Errorf("resolving config.yaml path: %w", err)
	}

	// DefaultCADir/DefaultClientCertDir are pre-set here, before Unmarshal,
	// rather than defaulted afterward like DefaultTimeoutSeconds below:
	// yaml.Unmarshal only overwrites fields actually present in the
	// document, so a config.yaml that omits the key (or predates this
	// default) keeps defaultCertDir, while one that explicitly sets it to
	// "" (opting out of any default) is respected instead of being forced
	// back — unlike a timeout, an empty path is a legitimate "no default"
	// choice, not an invalid value to correct.
	cfg := &Config{
		DefaultTimeoutSeconds: defaultTimeoutSeconds,
		DefaultCADir:          defaultCertDir,
		DefaultClientCertDir:  defaultCertDir,
		History:               true,
		path:                  path,
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		writeDefaultConfigFile(path)
		return cfg, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	cfg.path = path
	if cfg.DefaultTimeoutSeconds <= 0 {
		cfg.DefaultTimeoutSeconds = defaultTimeoutSeconds
	}
	backfillMissingSettings(path, string(data))
	return cfg, nil
}

// Save writes the configuration to config.yaml (restricted permissions: the
// file contains no secret, but its visibility is still worth limiting). The
// configuration directory is created if it doesn't exist yet (this user's
// first launch).
func (c *Config) Save() error {
	if c.path == "" {
		path, err := Path()
		if err != nil {
			return err
		}
		c.path = path
	}

	data, err := c.render()
	if err != nil {
		return fmt.Errorf("serializing config.yaml: %w", err)
	}
	if err := WriteFileAtomic(c.path, data); err != nil {
		return fmt.Errorf("writing %s: %w", c.path, err)
	}
	return nil
}

// WriteFileAtomic replaces path's content with data without ever leaving it
// cut short: the data goes to a temporary file in the same directory (created
// if needed, like the file, readable by its owner only), which then takes
// path's place. Written in place instead, a full disk or a crash midway
// would cost the previous content as well as the new one — the file is
// truncated before the first byte is written. Used for everything of the
// user's that is rewritten: config.yaml, the saved requests.
func WriteFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp") // created 0600
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

// render returns config.yaml's new content: the file as it stands — or, if
// there is none yet, the self-documented default — with the values held in
// memory written into it, and everything else left as it is.
//
// Writing the file back from the structure alone, as this used to do, lost
// on every successful connection the comments explaining each setting, any
// key this version doesn't know, and — the keys of empty values being left
// out — a default directory deliberately set to "": its built-in default
// came back on the next start.
func (c *Config) render() ([]byte, error) {
	fresh, err := yaml.Marshal(c)
	if err != nil {
		return nil, err
	}

	existing, err := os.ReadFile(c.path)
	if err != nil {
		existing = []byte(defaultConfigFileContent())
	}
	var document, values yaml.Node
	if yaml.Unmarshal(existing, &document) != nil || yaml.Unmarshal(fresh, &values) != nil ||
		len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode ||
		len(values.Content) != 1 || values.Content[0].Kind != yaml.MappingNode {
		// Not a file that can be updated in place (empty, or not a mapping):
		// nothing in it to preserve.
		return fresh, nil
	}

	settings, updated := document.Content[0], values.Content[0]
	for i := 0; i+1 < len(updated.Content); i += 2 {
		key, value := updated.Content[i], updated.Content[i+1]
		current := mappingValue(settings, key.Value)
		if current == nil {
			settings.Content = append(settings.Content, key, value)
			continue
		}
		// The value changes, the comments around it stay.
		head, line, foot := current.HeadComment, current.LineComment, current.FootComment
		*current = *value
		current.HeadComment, current.LineComment, current.FootComment = head, line, foot
	}

	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	if err := encoder.Encode(&document); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}

	// The encoder keeps the comments but not the blank lines that set each
	// documented setting apart from the previous one: put one back in front
	// of every top-level comment block.
	lines := strings.Split(out.String(), "\n")
	spaced := make([]string, 0, len(lines))
	for i, line := range lines {
		if i > 0 && strings.HasPrefix(line, "#") && lines[i-1] != "" && !strings.HasPrefix(lines[i-1], "#") {
			spaced = append(spaced, "")
		}
		spaced = append(spaced, line)
	}
	return []byte(strings.Join(spaced, "\n")), nil
}

// mappingValue returns the value node of key in a YAML mapping, nil if the
// mapping has no such key.
func mappingValue(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

// configFileHeader introduces the generated config.yaml (see
// defaultConfigFileContent) — written once, above every setting, on first
// launch only (an existing header is never touched by the backfill in
// backfillMissingSettings).
const configFileHeader = `# TermDevTools configuration file — generated automatically on first launch
# (see SPEC.md §9.1-§9.2). Specific to this user: two people running the
# same shared binary don't share a connection history. No secret is ever
# stored here: passwords, API key secrets, tokens and private key
# passphrases are asked again on connection, unless a cluster's entry says
# where to read them (secret_env, secret_file, below).
#
# Every setting below is shown at its default value; change or remove them
# as you see fit.
`

// configSettings lists every top-level config.yaml setting, in the order
// they're written: key is the YAML key used to detect whether a given
// setting is already present in an existing file (backfillMissingSettings),
// block is the comment-plus-value snippet inserted for it — either in the
// fresh file written on first launch, or appended for any of these settings
// still missing from an older file (e.g. one written before "mouse" or
// "default_ca_dir" existed). Each block leads with a blank line, so blocks
// can be concatenated directly one after another (or appended to existing
// content) with consistent spacing.
//
// The two directory settings default to defaultCertDir (RHEL/CentOS'
// standard system-wide TLS certificate directory) rather than being unset,
// so they're shown here as active values like every other setting.
var configSettings = []struct{ key, block string }{
	{"default_timeout_seconds", fmt.Sprintf(`
# Maximum time (in seconds) before a request fails with a timeout.
default_timeout_seconds: %d
`, defaultTimeoutSeconds)},
	{"language", `
# Interface language: "en" or "fr". Also switched live with F3 (which
# updates this line automatically).
language: en
`},
	{"mouse", `
# Mouse support (click to give the focus to a field or a list entry). Off by
# default: every mouse interaction has a full keyboard equivalent (SPEC.md
# §3-4), and leaving it off keeps the terminal's own selection and paste
# available (F2 copies the result either way, see SPEC.md §3.3).
mouse: false
`},
	{"history", `
# Query history: keeps the requests that were run, one history_<url>.jsonl
# file per cluster in this directory. Never the responses, nor request bodies
# that look like they contain a secret. "false" neither reads nor writes
# anything, and does not delete an existing file.
history: true
`},
	{"default_ca_dir", fmt.Sprintf(`
# Directory browsed by the certificate picker of the CA field (Enter on the
# field when entering a new connection, §3.0) to list the files to choose
# from. The field itself stays empty until a file is chosen.
default_ca_dir: %s
`, defaultCertDir)},
	{"default_client_cert_dir", fmt.Sprintf(`
# The same for the client certificate and key fields (mTLS). The same
# directory by default: change it if your client certificates live
# elsewhere.
default_client_cert_dir: %s
`, defaultCertDir)},
	{"clusters", `
# History of known clusters. Its order is the usage history: the most
# recently used one is automatically moved to the top (§9.2). Filled in and
# updated automatically after every successful connection — empty on first
# launch.
# Optional, per cluster: "distribution: opensearch" (or elasticsearch) and
# "version: 2.19" replace the automatic detection when it can't succeed (a
# proxy hiding the cluster, OpenSearch in compatibility mode).
# Also optional, per cluster: "proxy: http://host:3128" (or socks5://...)
# reaches it through that proxy, "proxy: none" directly. Without it, the
# HTTPS_PROXY, HTTP_PROXY and NO_PROXY environment variables decide.
# Also optional, per cluster, never written by the program:
# "secret_env: ES_PW" or "secret_file: ~/.es.secret" (absolute, or ~/) say
# where its secret is, read when its connection form opens. The file is
# yours to protect (chmod 600).
# "protection: confirm" asks before sending a request that writes,
# "protection: read_only" refuses it, and "label: PROD" names the cluster in
# the banner either level shows. Both are set from the connection form.
clusters: []
`},
}

// defaultConfigFileContent renders the full config.yaml written on first
// launch: the header followed by every setting at its default value.
func defaultConfigFileContent() string {
	var b strings.Builder
	b.WriteString(configFileHeader)
	for _, s := range configSettings {
		b.WriteString(s.block)
	}
	return b.String()
}

// writeDefaultConfigFile creates config.yaml at path, pre-filled from
// defaultConfigFileContent (see Load, called only when the file doesn't
// exist yet). Best-effort and silent: a failure here (e.g. a read-only
// filesystem) must not stop the app from starting — it still runs fine off
// the in-memory defaults, and later explicit saves (Ctrl+S, F3, a
// successful connection) surface their own errors as usual if the problem
// persists.
func writeDefaultConfigFile(path string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	_ = os.WriteFile(path, []byte(defaultConfigFileContent()), 0o600)
}

// settingKeyPresent reports whether key already appears in content as a
// YAML mapping key at the start of a line — commented-out counts too (e.g.
// "#default_ca_dir:"), since that's exactly how an unset optional setting
// is documented by this same package: once shown, a setting must not be
// re-appended just because it's still at its default.
func settingKeyPresent(content, key string) bool {
	re := regexp.MustCompile(`(?m)^[ \t]*#?[ \t]*` + regexp.QuoteMeta(key) + `[ \t]*:`)
	return re.MatchString(content)
}

// backfillMissingSettings appends, to the existing config.yaml at path
// (whose current content is passed in as content, already read by Load),
// any of configSettings not already present in it — so a config.yaml
// written by an older version of the program (before some setting existed)
// still ends up documenting every setting a current one supports, without
// touching what the user already has. A no-op, as it should be, once every
// setting has been backfilled once. Best-effort and silent, same rationale
// as writeDefaultConfigFile.
func backfillMissingSettings(path, content string) {
	var missing strings.Builder
	for _, s := range configSettings {
		if !settingKeyPresent(content, s.key) {
			missing.WriteString(s.block)
		}
	}
	if missing.Len() == 0 {
		return
	}

	updated := strings.TrimRight(content, "\n") + "\n" +
		"\n# Settings added automatically at startup (missing from this file):\n" +
		missing.String()
	_ = WriteFileAtomic(path, []byte(updated))
}

// Promote inserts or updates cluster (identified by its URL) then moves it
// to the front of the list — the order of Clusters acts as usage history
// (most recent first). Must only be called after a successful connection.
func (c *Config) Promote(cluster Cluster) {
	filtered := make([]Cluster, 0, len(c.Clusters)+1)
	filtered = append(filtered, cluster)
	for _, cl := range c.Clusters {
		if cl.URL != cluster.URL {
			filtered = append(filtered, cl)
		}
	}
	c.Clusters = filtered
}

// NormalizeProtection returns the protection level a Cluster.Protection
// value stands for — ignoring case and surrounding spaces, absent meaning
// ProtectionNone — and whether it is one of the known levels at all. An
// unknown value (a typo made by hand in config.yaml: "readonly") gives the
// most restrictive level, ProtectionReadOnly: a mistake must not turn a
// cluster's protection off without a word. The caller says so.
func NormalizeProtection(value string) (level string, known bool) {
	switch level := strings.ToLower(strings.TrimSpace(value)); level {
	case "":
		return ProtectionNone, true
	case ProtectionNone, ProtectionConfirm, ProtectionReadOnly:
		return level, true
	}
	return ProtectionReadOnly, false
}
