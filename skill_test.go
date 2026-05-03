package incur

import (
	"regexp"
	"strings"
	"testing"
)

func TestSkillGenerate(t *testing.T) {
	t.Run("generates skill file heading", func(t *testing.T) {
		got := Generate("test", []CommandInfo{{Name: "ping", Description: "Health check"}}, nil)
		want := "# test ping\n\nHealth check"
		if got != want {
			t.Fatalf("Generate() =\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("includes arguments table", func(t *testing.T) {
		got := Generate("test", []CommandInfo{{
			Name:        "greet",
			Description: "Greet someone",
			ArgsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"name": {Type: "string", Description: "Name to greet"},
				},
				Required: []string{"name"},
			},
		}}, nil)
		assertOutputContainsAll(t, got, []string{
			"## Arguments",
			"| `name` | `string` | yes | Name to greet |",
		})
	})

	t.Run("includes options table and deprecated descriptions", func(t *testing.T) {
		got := Generate("test", []CommandInfo{{
			Name:        "deploy",
			Description: "Deploy app",
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"region":  {Type: "string", Description: "Target region"},
					"verbose": {Type: "boolean", Default: false, Description: "Show details"},
					"zone":    {Type: "string", Description: "Availability zone", Deprecated: true},
				},
			},
		}}, nil)
		assertOutputContainsAll(t, got, []string{
			"## Options",
			"| `--verbose` | `boolean` | `false` | Show details |",
			"**Deprecated.** Availability zone",
		})
		assertOutputNotContains(t, got, []string{"**Deprecated.** Target region"})
	})

	t.Run("includes output schema and expands nested arrays", func(t *testing.T) {
		got := Generate("test", []CommandInfo{{
			Name:        "list",
			Description: "List items",
			OutputSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"items": {
						Type: "array",
						Items: &JSONSchema{
							Type: "object",
							Properties: map[string]*JSONSchema{
								"id":   {Type: "number"},
								"meta": {Type: "object", Properties: map[string]*JSONSchema{"tag": {Type: "string"}}, Required: []string{"tag"}},
							},
							Required: []string{"id", "meta"},
						},
					},
				},
				Required: []string{"items"},
			},
		}}, nil)
		assertOutputContainsAll(t, got, []string{
			"## Output",
			"| `items` | `array` | yes |  |",
			"| `items[].id` | `number` | yes |  |",
			"| `items[].meta` | `object` | yes |  |",
			"| `items[].meta.tag` | `string` | yes |  |",
		})
	})

	t.Run("includes environment variables table", func(t *testing.T) {
		got := Generate("test", []CommandInfo{{
			Name:        "deploy",
			Description: "Deploy app",
			EnvSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"API_TOKEN": {Type: "string", Description: "Auth token"}},
				Required:   []string{"API_TOKEN"},
			},
		}}, nil)
		assertOutputContainsAll(t, got, []string{"## Environment Variables", "`API_TOKEN`", "Auth token"})
	})

	t.Run("includes examples and hints", func(t *testing.T) {
		got := Generate("tool", []CommandInfo{{
			Name:        "greet",
			Description: "Greet someone",
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"name": {Type: "string", Description: "Name to greet"}},
				Required:   []string{"name"},
			},
			OptionsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"loud": {Type: "boolean", Default: false, Description: "Shout"}},
			},
			Examples: []Example{{Description: "Greet the world", Command: "greet world --loud"}},
			Hint:     "Use --loud sparingly.",
		}}, nil)
		assertOutputContainsAll(t, got, []string{
			"Name to greet",
			"Shout",
			"## Examples",
			"# Greet the world",
			"tool greet world --loud",
			"> Use --loud sparingly.",
		})
	})

	t.Run("omits sections when not applicable and concatenates commands", func(t *testing.T) {
		got := Generate("test", []CommandInfo{
			{Name: "ping", Description: "Health check"},
			{Name: "pong", Description: "Pong back"},
		}, nil)
		assertOutputNotContains(t, got, []string{"## Arguments", "## Options", "## Output"})
		assertOutputContainsAll(t, got, []string{"# test ping", "# test pong"})
	})

	t.Run("root command has no trailing space", func(t *testing.T) {
		got := Generate("my-cli", []CommandInfo{
			{
				Description: "Fetch a URL",
				ArgsSchema: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"url": {Type: "string", Description: "URL to fetch"},
					},
					Required: []string{"url"},
				},
			},
			{Name: "auth", Description: "Auth commands"},
		}, nil)
		assertOutputContainsAll(t, got, []string{"# my-cli\n\nFetch a URL", "| `url` | `string` | yes | URL to fetch |", "# my-cli auth"})
		assertOutputNotContains(t, got, []string{"# my-cli \n"})
	})
}

func TestSkillIndex(t *testing.T) {
	t.Run("generates compact command index", func(t *testing.T) {
		got := Index("test", []CommandInfo{
			{Name: "ping", Description: "Health check"},
			{
				Name:        "greet",
				Description: "Greet someone",
				ArgsSchema: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"name": {Type: "string"},
					},
					Required: []string{"name"},
				},
			},
		}, "")
		assertOutputContainsAll(t, got, []string{
			"# test\n\n| Command | Description |",
			"| `test ping` | Health check |",
			"| `test greet <name>` | Greet someone |",
			"Run `test --llms-full` for full manifest. Run `test <command> --schema` for argument details.",
		})
	})

	t.Run("uses brackets for optional args and handles missing descriptions", func(t *testing.T) {
		got := Index("test", []CommandInfo{
			{
				Name: "install",
				ArgsSchema: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"package": {Type: "string"},
					},
				},
			},
			{Name: "ping"},
		}, "")
		assertOutputContainsAll(t, got, []string{"`test install [package]`", "| `test ping` |  |"})
	})
}

func TestSkillHash(t *testing.T) {
	a := []CommandInfo{{Name: "ping", Description: "Health check"}}
	b := []CommandInfo{{Name: "ping", Description: "Check health"}}
	c := []CommandInfo{{Name: "greet", ArgsSchema: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"name": {Type: "string"}}}}}
	d := []CommandInfo{{Name: "greet", ArgsSchema: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"age": {Type: "number"}, "name": {Type: "string"}}}}}

	firstHash := Hash(a)
	secondHash := Hash(a)
	if firstHash != secondHash {
		t.Fatal("Hash() is not stable")
	}
	if Hash(a) == Hash(append(a, CommandInfo{Name: "greet", Description: "Say hello"})) {
		t.Fatal("Hash() did not change when command was added")
	}
	if Hash(a) == Hash(b) {
		t.Fatal("Hash() did not change when description changed")
	}
	if Hash(c) == Hash(d) {
		t.Fatal("Hash() did not change when schema changed")
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(Hash(a)) {
		t.Fatalf("Hash() = %q, want 16-char hex", Hash(a))
	}
}

func TestSkillSplit(t *testing.T) {
	commands := []CommandInfo{
		{Name: "auth login", Description: "Log in"},
		{Name: "auth status", Description: "Check status"},
		{Name: "pr list", Description: "List PRs"},
		{Name: "pr create", Description: "Create PR"},
	}
	groups := map[string]string{
		"auth": "Authenticate with GitHub",
		"pr":   "Manage pull requests",
	}

	t.Run("depth 0 returns single file", func(t *testing.T) {
		files := Split("gh", commands, 0, groups)
		if len(files) != 1 || files[0].Dir != "" {
			t.Fatalf("files = %#v, want single root file", files)
		}
		assertOutputContainsAll(t, files[0].Content, []string{"name: gh", "Run `gh --help` for usage details.", "# gh auth login", "# gh pr list"})
	})

	t.Run("depth 1 groups by first segment with frontmatter", func(t *testing.T) {
		files := Split("gh", commands, 1, groups)
		gotDirs := []string{files[0].Dir, files[1].Dir}
		if strings.Join(gotDirs, ",") != "auth,pr" {
			t.Fatalf("dirs = %#v, want auth/pr", gotDirs)
		}
		assertOutputContainsAll(t, files[0].Content, []string{
			"name: gh-auth",
			"description: Authenticate with GitHub. Run `gh auth --help` for usage details.",
			"requires_bin: gh",
			"command: gh auth",
			"# gh auth login",
			"---\n\n# gh auth status",
		})
	})

	t.Run("depth 2 groups by first two segments", func(t *testing.T) {
		files := Split("gh", commands, 2, nil)
		gotDirs := []string{}
		for _, file := range files {
			gotDirs = append(gotDirs, file.Dir)
		}
		if strings.Join(gotDirs, ",") != "auth-login,auth-status,pr-create,pr-list" {
			t.Fatalf("dirs = %#v", gotDirs)
		}
		assertOutputContainsAll(t, files[0].Content, []string{"Run `gh auth login --help` for usage details."})
	})

	t.Run("quotes descriptions containing colon-space", func(t *testing.T) {
		files := Split("app", []CommandInfo{{Name: "search list", Description: "List results"}}, 1, map[string]string{
			"search": "Search items. Use key: value for precision",
		})
		assertOutputContainsAll(t, files[0].Content, []string{`description: "Search items. Use key: value for precision. Run ` + "`app search --help`" + ` for usage details."`})
	})

	t.Run("root command gets separate file at depth 1", func(t *testing.T) {
		files := Split("my-cli", []CommandInfo{
			{
				Description: "Fetch a URL",
				ArgsSchema: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"url": {Type: "string", Description: "URL to fetch"},
					},
					Required: []string{"url"},
				},
			},
			{Name: "auth login", Description: "Log in"},
			{Name: "auth status", Description: "Check status"},
		}, 1, nil)
		if len(files) != 2 || files[0].Dir != "auth" || files[1].Dir != "my-cli" {
			t.Fatalf("files = %#v", files)
		}
		root := files[1].Content
		assertOutputContainsAll(t, root, []string{"name: my-cli", "command: my-cli", "# my-cli", "| `url` | `string` | yes | URL to fetch |"})
		assertOutputNotContains(t, root, []string{"# my-cli "})
	})

	t.Run("depth 0 includes root command in single file", func(t *testing.T) {
		files := Split("my-cli", []CommandInfo{
			{Description: "Fetch a URL"},
			{Name: "auth login", Description: "Log in"},
		}, 0, nil)
		if len(files) != 1 || files[0].Dir != "" {
			t.Fatalf("files = %#v, want single root file", files)
		}
		assertOutputContainsAll(t, files[0].Content, []string{"# my-cli\n\nFetch a URL", "# my-cli auth login"})
		assertOutputNotContains(t, files[0].Content, []string{"# my-cli \n"})
	})
}
