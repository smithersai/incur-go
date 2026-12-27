package incur

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestRouteCanonicalizesNestedAliasesWithoutConsumingLeafOperands(t *testing.T) {
	leaf := &CommandDef{Aliases: []string{"ls"}}
	cli := New("app").Group("projects", New("projects", WithAliases("p")).Command("list", leaf))
	r := cli.resolve([]string{"p", "ls", "p", "--id=2"})
	if r.entry == nil || r.entry.Def != leaf {
		t.Fatalf("wrong leaf: %#v", r.entry)
	}
	contractEqual(t, r.path, []string{"projects", "list"})
	contractEqual(t, r.rest, []string{"p", "--id=2"})
}

func TestRouteRegistrationThroughGroupAliasAddsCanonicalSibling(t *testing.T) {
	group := New("project", WithAliases("p")).Command("show", nil)
	cli := New("app").Group("project", group).Command("p list", nil)
	contractEqual(t, canonicalCommandNames(cli.commands), []string{"project"})
	contractEqual(t, canonicalCommandNames(group.commands), []string{"list", "show"})
}

func TestRouteNestedRegistrationNormalizesWhitespace(t *testing.T) {
	leaf := &CommandDef{Name: "internal"}
	cli := New("app").Command("  team\t  build\n status ", leaf)
	r := cli.resolve([]string{"team", "build", "status"})
	if r.entry == nil || r.entry.Def != leaf || leaf.Name != "internal" {
		t.Fatalf("route %#v, leaf %#v", r, leaf)
	}
	contractEqual(t, r.path, []string{"team", "build", "status"})
}

func TestRouteGroupRootFallbackKeepsUnmatchedOperand(t *testing.T) {
	root := &CommandDef{}
	cli := New("app", WithRootCommand(&CommandDef{})).Group("show", New("viewer", WithRootCommand(root)))
	r := cli.resolve([]string{"show", "report", "--raw"})
	if r.entry == nil || r.entry.Def != root {
		t.Fatalf("wrong fallback: %#v", r.entry)
	}
	contractEqual(t, r.path, []string{"show"})
	contractEqual(t, r.rest, []string{"report", "--raw"})
}

func TestRouteSchemaLookupRejectsOperandFallback(t *testing.T) {
	group := New("team", WithRootCommand(&CommandDef{}))
	cli := New("app").Group("team", group)
	r := cli.resolveForSchema([]string{"team", "invalid"})
	if r.entry != nil || r.errorToken != "invalid" || r.group != group {
		t.Fatalf("unexpected schema resolution: %#v", r)
	}
}

func TestRouteGroupSchemaKeepsNamespaceDespiteRootHandler(t *testing.T) {
	group := New("team", WithRootCommand(&CommandDef{})).Command("list", nil)
	r := New("app").Group("team", group).resolveForSchema([]string{"team"})
	if r.entry != nil || r.group != group || r.errorToken != "" {
		t.Fatalf("unexpected group resolution: %#v", r)
	}
}

func TestRouteGroupRootReceivesFlagsAheadOfSubcommandLikeOperand(t *testing.T) {
	root := &CommandDef{OutputPolicy: OutputPolicyAll}
	group := New("team", WithOutputPolicy(OutputPolicyAgentOnly), WithRootCommand(root)).Command("list", nil)
	r := New("app").Group("team", group).resolve([]string{"team", "--name", "list"})
	if r.entry == nil || r.entry.Def != root || r.outputPolicy != OutputPolicyAll {
		t.Fatalf("unexpected route: %#v", r)
	}
	contractEqual(t, r.rest, []string{"--name", "list"})
}

func TestRouteFetchFallbackRejectsNearMissInsteadOfSendingIt(t *testing.T) {
	cli := New("app", WithRootCommand(&CommandDef{FetchHandler: true})).Command("status", nil)
	r := cli.resolve([]string{"statu", "--id=3"})
	if r.entry != nil || r.group != cli || r.errorToken != "statu" {
		t.Fatalf("unexpected fetch fallback: %#v", r)
	}
	contractEqual(t, r.rest, []string{"statu", "--id=3"})
}

func TestRouteFetchFallbackAcceptsUnrelatedPathVerbatim(t *testing.T) {
	root := &CommandDef{FetchHandler: true}
	cli := New("app", WithRootCommand(root)).Command("status", nil)
	argv := []string{"/v1/projects?full=true", "--header", "x=y"}
	r := cli.resolve(argv)
	if r.entry == nil || r.entry.Def != root {
		t.Fatalf("unexpected route: %#v", r)
	}
	contractEqual(t, r.rest, argv)
}

func TestRouteResolvingSiblingDoesNotReuseGroupMiddleware(t *testing.T) {
	calls := []string{}
	mark := func(name string) MiddlewareFunc {
		return func(_ *Context, next func() error) error { calls = append(calls, name); return next() }
	}
	cli := New("app", WithMiddleware(mark("root"))).Group("a", New("a", WithMiddleware(mark("a"))).Command("run", nil)).Group("b", New("b", WithMiddleware(mark("b"))).Command("run", nil))
	a := cli.resolve([]string{"a", "run"})
	b := cli.resolve([]string{"b", "run"})
	for _, r := range []resolvedCommand{a, b, a} {
		if err := ComposeMiddleware(r.middlewares, nil)(); err != nil {
			t.Fatal(err)
		}
	}
	contractEqual(t, calls, []string{"root", "a", "root", "b", "root", "a"})
}

func TestConfigFlatPathTakesPriorityOverNestedSection(t *testing.T) {
	cfg := map[string]any{"commands": map[string]any{"team list": map[string]any{"limit": 1}, "team": map[string]any{"list": map[string]any{"limit": 2}}}}
	got, err := defaultsForPath(cfg, []string{"team", "list"})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, map[string]any{"limit": 1})
}

func TestConfigGroupOptionsDoNotLeakToAbsentChild(t *testing.T) {
	cfg := map[string]any{"options": map[string]any{"limit": 1}, "commands": map[string]any{"team": map[string]any{"options": map[string]any{"limit": 2}, "commands": map[string]any{}}}}
	got, err := defaultsForPath(cfg, []string{"team", "list"})
	if err != nil || got != nil {
		t.Fatalf("got %#v, %v", got, err)
	}
}

func TestConfigMalformedIntermediateSectionNamesEntirePath(t *testing.T) {
	cfg := map[string]any{"commands": map[string]any{"team": "not an object"}}
	_, err := defaultsForPath(cfg, []string{"team", "repo", "list"})
	var parse *ParseError
	if !errors.As(err, &parse) || parse.Message != "Invalid config section for 'team repo list': expected an object" {
		t.Fatal(err)
	}
}

func TestConfigDirectChildOverridesSameNameInCommandsContainer(t *testing.T) {
	team := map[string]any{"list": map[string]any{"limit": 2}, "commands": map[string]any{"list": map[string]any{"limit": 1}}}
	got, err := defaultsForPath(map[string]any{"commands": map[string]any{"team": team}}, []string{"team", "list"})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, map[string]any{"limit": 2})
}

func TestConfigLoaderUsesCanonicalPathForAliasedLeaf(t *testing.T) {
	cwd := t.TempDir()
	loader := func(path string) (map[string]any, error) {
		contractEqual(t, path, filepath.Join(cwd, "settings.json"))
		return map[string]any{"commands": map[string]any{"show": map[string]any{"limit": 2}, "s": map[string]any{"limit": 5}}}, nil
	}
	cli := New("app", WithConfigOptions(ConfigOptions{Loader: loader})).Command("show", &CommandDef{Aliases: []string{"s"}})
	got, err := cli.loadDefaults(builtinFlags{configPath: "settings.json"}, cli.resolve([]string{"s"}).path, ServeOptions{Cwd: cwd})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, map[string]any{"limit": 2})
}

func TestConfigDiscoverySkipsLoaderWhenAllNamedFilesMissing(t *testing.T) {
	cli := New("app", WithConfigOptions(ConfigOptions{Files: []string{"missing.json"}, Loader: func(string) (map[string]any, error) { t.Fatal("unexpected loader invocation"); return nil, nil }}))
	got, err := cli.loadDefaults(builtinFlags{}, nil, ServeOptions{Cwd: t.TempDir()})
	if got != nil || err != nil {
		t.Fatalf("got %#v, %v", got, err)
	}
}

func TestBuiltinDisabledConfigLeavesBothFormsForCommand(t *testing.T) {
	argv := []string{"show", "--profile=work", "--no-profile"}
	flags, err := parseBuiltinFlags(argv, ConfigOptions{Flag: "profile"})
	if err != nil || flags.noConfig || flags.configPath != "" {
		t.Fatalf("flags %#v, err %v", flags, err)
	}
	contractEqual(t, flags.filtered, argv)
}

func TestBuiltinCustomConfigFlagCanReenableDiscoveryWithEqualsInPath(t *testing.T) {
	flags, err := parseBuiltinFlags([]string{"--profile", "before", "--no-profile", "show", "--profile=a=b.json"}, ConfigOptions{Enabled: true, Flag: "profile"})
	if err != nil || flags.noConfig || flags.configPath != "a=b.json" {
		t.Fatalf("flags %#v, err %v", flags, err)
	}
	contractEqual(t, flags.filtered, []string{"show"})
}

func TestBuiltinLastExplicitFormatWinsAcrossShorthandAndLongForms(t *testing.T) {
	flags, err := parseBuiltinFlags([]string{"--format", "yaml", "show", "--json", "--format=md", "target"}, ConfigOptions{})
	if err != nil || !flags.formatExplicit || flags.format != FormatMarkdown {
		t.Fatalf("flags %#v, err %v", flags, err)
	}
	contractEqual(t, flags.filtered, []string{"show", "target"})
}

func TestBuiltinExplicitZeroWindowIsDifferentFromAbsentFlags(t *testing.T) {
	flags, err := parseBuiltinFlags([]string{"--token-limit=0", "--token-offset", "0", "--token-count"}, ConfigOptions{})
	if err != nil || flags.tokenLimit == nil || *flags.tokenLimit != 0 || flags.tokenOffset == nil || *flags.tokenOffset != 0 || !flags.tokenCount {
		t.Fatalf("flags %#v, err %v", flags, err)
	}
}

func TestBuiltinFilterConsumesExactlyOneTokenEvenWhenItLooksLikeAFlag(t *testing.T) {
	flags, err := parseBuiltinFlags([]string{"show", "--filter-output", "--json", "--domain", "abc"}, ConfigOptions{})
	if err != nil || flags.filter != "--json" || flags.formatExplicit {
		t.Fatalf("flags %#v, err %v", flags, err)
	}
	contractEqual(t, flags.filtered, []string{"show", "--domain", "abc"})
}

func TestBuiltinOffsetOverflowDoesNotWrapIntoValidWindow(t *testing.T) {
	_, err := parseBuiltinFlags([]string{"--token-offset=18446744073709551616"}, ConfigOptions{})
	var parse *ParseError
	if !errors.As(err, &parse) || parse.Message != "Invalid value for --token-offset" {
		t.Fatal(err)
	}
}
