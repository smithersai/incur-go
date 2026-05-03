# TypeScript Test Case Parity Ledger

Reference source for this audit: `/Users/williamcory/wevm-incur` at `f13afdd75e43925471c210017133b89d712aced5`.

This ledger mechanically inventories 939 TypeScript test invocations from reference test files and maps each case to the Go evidence bucket that covers the same behavior or the Go-specific replacement for TypeScript-only architecture tests.

Runtime caveat: the Go evidence cannot receive final green status on this host until executable launch is fixed; see `TEST_PARITY.md`.

| # | TS file:line | Suite | Test case | Go evidence bucket |
| ---: | --- | --- | --- | --- |
| 1 | `src/Cli.test.ts:85` | create | returns cli instance with name | cli_create_test.go |
| 2 | `src/Cli.test.ts:90` | create | accepts version and description options | cli_create_test.go |
| 3 | `src/Cli.test.ts:97` | command | registers a command and is chainable | cli_create_test.go |
| 4 | `src/Cli.test.ts:124` | config defaults | auto-loads <cli>.json for leaf commands | cli_config_test.go, parser_test.go |
| 5 | `src/Cli.test.ts:143` | config defaults | ignores a missing auto config file | cli_config_test.go, parser_test.go |
| 6 | `src/Cli.test.ts:148` | config defaults | root options coexist with subcommand keys | cli_config_test.go, parser_test.go |
| 7 | `src/Cli.test.ts:166` | config defaults | walks nested command sections in config tree | cli_config_test.go, parser_test.go |
| 8 | `src/Cli.test.ts:189` | config defaults | uses an explicit --config path instead of the auto file | cli_config_test.go, parser_test.go |
| 9 | `src/Cli.test.ts:212` | config defaults | --no-config disables earlier config flags, and a later --config wins again | cli_config_test.go, parser_test.go |
| 10 | `src/Cli.test.ts:246` | config defaults | fails when an explicit config file is missing | cli_config_test.go, parser_test.go |
| 11 | `src/Cli.test.ts:256` | config defaults | fails on invalid JSON config files | cli_config_test.go, parser_test.go |
| 12 | `src/Cli.test.ts:264` | config defaults | fails when the config file top level is not an object | cli_config_test.go, parser_test.go |
| 13 | `src/Cli.test.ts:272` | config defaults | fails when the selected config section is not an object | cli_config_test.go, parser_test.go |
| 14 | `src/Cli.test.ts:280` | config defaults | fails validation when config option values are invalid | cli_config_test.go, parser_test.go |
| 15 | `src/Cli.test.ts:293` | config defaults | argv overrides invalid config values at the CLI layer | cli_config_test.go, parser_test.go |
| 16 | `src/Cli.test.ts:305` | config defaults | built-in commands ignore config loading | cli_config_test.go, parser_test.go |
| 17 | `src/Cli.test.ts:313` | config defaults | config without flag does not reserve --config | cli_config_test.go, parser_test.go |
| 18 | `src/Cli.test.ts:326` | config defaults | --help shows config flags only when flag name is set | cli_config_test.go, parser_test.go |
| 19 | `src/Cli.test.ts:335` | config defaults | custom flag name is used for config path override | cli_config_test.go, parser_test.go |
| 20 | `src/Cli.test.ts:352` | config defaults | searches files list in order, first match wins | cli_config_test.go, parser_test.go |
| 21 | `src/Cli.test.ts:370` | config defaults | files: [] disables auto-discovery | cli_config_test.go, parser_test.go |
| 22 | `src/Cli.test.ts:388` | config defaults | files supports ~ for home directory | cli_config_test.go, parser_test.go |
| 23 | `src/Cli.test.ts:412` | config defaults | explicit --flag overrides files list | cli_config_test.go, parser_test.go |
| 24 | `src/Cli.test.ts:434` | config defaults | custom loader replaces JSON parsing | cli_config_test.go, parser_test.go |
| 25 | `src/Cli.test.ts:461` | config defaults | loader with files: [] receives undefined path | cli_config_test.go, parser_test.go |
| 26 | `src/Cli.test.ts:480` | config defaults | loader returning undefined applies no defaults | cli_config_test.go, parser_test.go |
| 27 | `src/Cli.test.ts:493` | config defaults | --no-flag skips loader entirely | cli_config_test.go, parser_test.go |
| 28 | `src/Cli.test.ts:515` | config defaults | loader errors propagate | cli_config_test.go, parser_test.go |
| 29 | `src/Cli.test.ts:534` | config defaults | --no-flag disables auto-discovery without prior --flag | cli_config_test.go, parser_test.go |
| 30 | `src/Cli.test.ts:544` | config defaults | --config without a value produces an error | cli_config_test.go, parser_test.go |
| 31 | `src/Cli.test.ts:550` | config defaults | --config= (empty value) produces an error | cli_config_test.go, parser_test.go |
| 32 | `src/Cli.test.ts:556` | config defaults | --no-settings works with custom flag name | cli_config_test.go, parser_test.go |
| 33 | `src/Cli.test.ts:566` | config defaults | camelCase config keys are accepted at cli level | cli_config_test.go, parser_test.go |
| 34 | `src/Cli.test.ts:582` | config defaults | config defaults with only subcommand namespaces yields no option defaults | cli_config_test.go, parser_test.go |
| 35 | `src/Cli.test.ts:597` | config defaults | explicit --flag path is forwarded to custom loader | cli_config_test.go, parser_test.go |
| 36 | `src/Cli.test.ts:622` | serve | outputs data only by default | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 37 | `src/Cli.test.ts:638` | serve | --full-output outputs full envelope | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 38 | `src/Cli.test.ts:659` | serve | parses positional args by schema key order | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 39 | `src/Cli.test.ts:674` | serve | serializes output as TOON | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 40 | `src/Cli.test.ts:690` | serve | outputs error details for unknown command | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 41 | `src/Cli.test.ts:706` | serve | outputs human error for unknown command in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 42 | `src/Cli.test.ts:722` | serve | --full-output outputs full error envelope for unknown command | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 43 | `src/Cli.test.ts:743` | serve | suggests similar command for typos | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 44 | `src/Cli.test.ts:763` | serve | suggests similar command for typos in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 45 | `src/Cli.test.ts:781` | serve | suggests builtin commands for typos | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 46 | `src/Cli.test.ts:791` | serve | preserves flags in suggestion CTA | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 47 | `src/Cli.test.ts:799` | serve | no suggestion when input is too far from any command | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 48 | `src/Cli.test.ts:807` | serve | suggests similar subcommand for typos | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 49 | `src/Cli.test.ts:829` | serve | wraps handler errors in error output | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 50 | `src/Cli.test.ts:846` | serve | wraps handler errors in human format in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 51 | `src/Cli.test.ts:864` | serve | IncurError in run() populates code/retryable | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 52 | `src/Cli.test.ts:886` | serve | IncurError shows human format in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 53 | `src/Cli.test.ts:908` | serve | ValidationError includes fieldErrors | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 54 | `src/Cli.test.ts:922` | serve | ValidationError shows human format in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 55 | `src/Cli.test.ts:938` | serve | ValidationError preserves Zod messages in machine output | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 56 | `src/Cli.test.ts:962` | serve | ValidationError shows invalid option messages in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 57 | `src/Cli.test.ts:981` | serve | ValidationError shows missing required options in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 58 | `src/Cli.test.ts:997` | serve | ValidationError shows invalid enum messages in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 59 | `src/Cli.test.ts:1015` | serve | ValidationError shows positional refinement messages in TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 60 | `src/Cli.test.ts:1033` | serve | agent is true when not TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 61 | `src/Cli.test.ts:1047` | serve | agent is false when TTY | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 62 | `src/Cli.test.ts:1063` | serve | supports async handlers | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 63 | `src/Cli.test.ts:1079` | serve | --format json outputs JSON data | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 64 | `src/Cli.test.ts:1086` | serve | --json is shorthand for --format json | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 65 | `src/Cli.test.ts:1093` | serve | --json parses top-level JSON strings instead of quoting them again | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 66 | `src/Cli.test.ts:1104` | serve | --full-output --format json outputs full envelope as JSON | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 67 | `src/Cli.test.ts:1114` | serve | error output respects --format json | cli_routing_test.go, cli_output_test.go, cli_cta_test.go, errors_test.go |
| 68 | `src/Cli.test.ts:1130` | --llms-full | outputs manifest with version and commands | cli_llms_test.go, skill_test.go |
| 69 | `src/Cli.test.ts:1142` | --llms-full | manifest includes schema.input from args and options | cli_llms_test.go, skill_test.go |
| 70 | `src/Cli.test.ts:1166` | --llms-full | manifest includes schema.output when defined | cli_llms_test.go, skill_test.go |
| 71 | `src/Cli.test.ts:1184` | --llms-full | manifest omits schema when no schemas defined | cli_llms_test.go, skill_test.go |
| 72 | `src/Cli.test.ts:1193` | --llms-full | nested commands appear with full path in manifest | cli_llms_test.go, skill_test.go |
| 73 | `src/Cli.test.ts:1215` | --llms-full | deeply nested commands in manifest | cli_llms_test.go, skill_test.go |
| 74 | `src/Cli.test.ts:1231` | --llms-full | defaults to markdown format | cli_llms_test.go, skill_test.go |
| 75 | `src/Cli.test.ts:1240` | --llms-full | respects --format yaml | cli_llms_test.go, skill_test.go |
| 76 | `src/Cli.test.ts:1249` | --llms-full | full manifest snapshot | cli_llms_test.go, skill_test.go |
| 77 | `src/Cli.test.ts:1314` | --llms-full | --llms --format md outputs skill files | cli_llms_test.go, skill_test.go |
| 78 | `src/Cli.test.ts:1332` | --llms | outputs compact command index | cli_llms_test.go, skill_test.go |
| 79 | `src/Cli.test.ts:1360` | --llms | --llms --json strips schemas | cli_llms_test.go, skill_test.go |
| 80 | `src/Cli.test.ts:1379` | --llms | scopes to subtree | cli_llms_test.go, skill_test.go |
| 81 | `src/Cli.test.ts:1393` | --llms | --llms includes root command | cli_llms_test.go, skill_test.go |
| 82 | `src/Cli.test.ts:1407` | --llms | --llms-full includes root command with args/options | cli_llms_test.go, skill_test.go |
| 83 | `src/Cli.test.ts:1427` | --schema | returns command schema in toon format | schema_cli_test.go |
| 84 | `src/Cli.test.ts:1443` | --schema | returns command schema as JSON | schema_cli_test.go |
| 85 | `src/Cli.test.ts:1499` | --schema | on root command | schema_cli_test.go |
| 86 | `src/Cli.test.ts:1513` | --schema | on unknown command shows error | schema_cli_test.go |
| 87 | `src/Cli.test.ts:1521` | --schema | on unknown command suggests similar | schema_cli_test.go |
| 88 | `src/Cli.test.ts:1529` | --schema | on group shows available commands | schema_cli_test.go |
| 89 | `src/Cli.test.ts:1541` | --schema | omits empty schema sections | schema_cli_test.go |
| 90 | `src/Cli.test.ts:1550` | subcommands | creates a command group with name and description | cli_routing_test.go, help_test.go, incur_test.go |
| 91 | `src/Cli.test.ts:1556` | subcommands | group registers sub-commands and is chainable | cli_routing_test.go, help_test.go, incur_test.go |
| 92 | `src/Cli.test.ts:1562` | subcommands | routes to sub-command | cli_routing_test.go, help_test.go, incur_test.go |
| 93 | `src/Cli.test.ts:1576` | subcommands | sub-command receives parsed args and options | cli_routing_test.go, help_test.go, incur_test.go |
| 94 | `src/Cli.test.ts:1593` | subcommands | --full-output shows full command path in meta | cli_routing_test.go, help_test.go, incur_test.go |
| 95 | `src/Cli.test.ts:1612` | subcommands | routes to deeply nested sub-commands | cli_routing_test.go, help_test.go, incur_test.go |
| 96 | `src/Cli.test.ts:1628` | subcommands | nested group shows full path in full-output meta | cli_routing_test.go, help_test.go, incur_test.go |
| 97 | `src/Cli.test.ts:1649` | subcommands | unknown subcommand lists available commands | cli_routing_test.go, help_test.go, incur_test.go |
| 98 | `src/Cli.test.ts:1669` | subcommands | unknown subcommand shows human error in TTY | cli_routing_test.go, help_test.go, incur_test.go |
| 99 | `src/Cli.test.ts:1689` | subcommands | group without subcommand shows help | cli_routing_test.go, help_test.go, incur_test.go |
| 100 | `src/Cli.test.ts:1721` | subcommands | sub-commands from separate module can be mounted | cli_routing_test.go, help_test.go, incur_test.go |
| 101 | `src/Cli.test.ts:1738` | subcommands | error in sub-command wraps in error envelope | cli_routing_test.go, help_test.go, incur_test.go |
| 102 | `src/Cli.test.ts:1756` | subcommands | error in sub-command shows human format in TTY | cli_routing_test.go, help_test.go, incur_test.go |
| 103 | `src/Cli.test.ts:1775` | subcommands | group error respects --format json | cli_routing_test.go, help_test.go, incur_test.go |
| 104 | `src/Cli.test.ts:1791` | cta | string shorthand for cta commands | cli_cta_test.go, cli_skills_staleness_test.go |
| 105 | `src/Cli.test.ts:1807` | cta | tuple shorthand with description | cli_cta_test.go, cli_skills_staleness_test.go |
| 106 | `src/Cli.test.ts:1827` | cta | tuple form with args/options | cli_cta_test.go, cli_skills_staleness_test.go |
| 107 | `src/Cli.test.ts:1856` | cta | tuple form boolean args format as placeholders | cli_cta_test.go, cli_skills_staleness_test.go |
| 108 | `src/Cli.test.ts:1874` | cta | custom cta description | cli_cta_test.go, cli_skills_staleness_test.go |
| 109 | `src/Cli.test.ts:1892` | cta | plain return omits meta.cta | cli_cta_test.go, cli_skills_staleness_test.go |
| 110 | `src/Cli.test.ts:1901` | cta | empty commands array omits meta.cta | cli_cta_test.go, cli_skills_staleness_test.go |
| 111 | `src/Cli.test.ts:1914` | cta | error() with cta | cli_cta_test.go, cli_skills_staleness_test.go |
| 112 | `src/Cli.test.ts:1939` | cta | error() without cta omits meta.cta | cli_cta_test.go, cli_skills_staleness_test.go |
| 113 | `src/Cli.test.ts:1953` | cta | thrown error does not include cta | cli_cta_test.go, cli_skills_staleness_test.go |
| 114 | `src/Cli.test.ts:1967` | cta | ok() cta works with sub-commands | cli_cta_test.go, cli_skills_staleness_test.go |
| 115 | `src/Cli.test.ts:2000` | leaf cli | create with run returns a cli with command method | cli_routing_test.go, help_test.go, incur_test.go |
| 116 | `src/Cli.test.ts:2006` | leaf cli | serves without a command name in argv | cli_routing_test.go, help_test.go, incur_test.go |
| 117 | `src/Cli.test.ts:2015` | leaf cli | parses args and options | cli_routing_test.go, help_test.go, incur_test.go |
| 118 | `src/Cli.test.ts:2030` | leaf cli | command option named verbose is parsed by the command | cli_routing_test.go, help_test.go, incur_test.go |
| 119 | `src/Cli.test.ts:2046` | leaf cli | --full-output outputs full envelope | cli_routing_test.go, help_test.go, incur_test.go |
| 120 | `src/Cli.test.ts:2060` | leaf cli | --format json works | cli_routing_test.go, help_test.go, incur_test.go |
| 121 | `src/Cli.test.ts:2066` | leaf cli | errors wrap in error envelope | cli_routing_test.go, help_test.go, incur_test.go |
| 122 | `src/Cli.test.ts:2081` | leaf cli | errors show human format in TTY | cli_routing_test.go, help_test.go, incur_test.go |
| 123 | `src/Cli.test.ts:2097` | leaf cli | can be mounted on a parent as a single command | cli_routing_test.go, help_test.go, incur_test.go |
| 124 | `src/Cli.test.ts:2112` | leaf cli | mounted leaf with args/options works | cli_routing_test.go, help_test.go, incur_test.go |
| 125 | `src/Cli.test.ts:2130` | leaf cli | mounted leaf appears in --llms manifest | cli_routing_test.go, help_test.go, incur_test.go |
| 126 | `src/Cli.test.ts:2147` | help | router with no subcommand shows help | cli_routing_test.go, help_test.go, incur_test.go |
| 127 | `src/Cli.test.ts:2185` | help | --help on root shows help | cli_routing_test.go, help_test.go, incur_test.go |
| 128 | `src/Cli.test.ts:2223` | help | --help on leaf shows command help | cli_routing_test.go, help_test.go, incur_test.go |
| 129 | `src/Cli.test.ts:2255` | help | group with no subcommand shows help | cli_routing_test.go, help_test.go, incur_test.go |
| 130 | `src/Cli.test.ts:2289` | help | root command with required args shows help when no args provided (human) | cli_routing_test.go, help_test.go, incur_test.go |
| 131 | `src/Cli.test.ts:2303` | help | root command with optional args runs command when no args provided (human) | cli_routing_test.go, help_test.go, incur_test.go |
| 132 | `src/Cli.test.ts:2315` | help | root command with optional args runs command when no args provided (agent) | cli_routing_test.go, help_test.go, incur_test.go |
| 133 | `src/Cli.test.ts:2325` | help | invalid subcommand in group returns COMMAND_NOT_FOUND instead of falling through to root | cli_routing_test.go, help_test.go, incur_test.go |
| 134 | `src/Cli.test.ts:2340` | help | --version outputs version string | cli_routing_test.go, help_test.go, incur_test.go |
| 135 | `src/Cli.test.ts:2352` | help | --help takes precedence over --version | cli_routing_test.go, help_test.go, incur_test.go |
| 136 | `src/Cli.test.ts:2386` | help | --help shows hint after examples | cli_routing_test.go, help_test.go, incur_test.go |
| 137 | `src/Cli.test.ts:2416` | help | --help omits hint when not set | cli_routing_test.go, help_test.go, incur_test.go |
| 138 | `src/Cli.test.ts:2429` | env | parses env vars and passes to handler | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 139 | `src/Cli.test.ts:2446` | env | env validation error for missing required var | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 140 | `src/Cli.test.ts:2464` | env | env validation error for invalid var shows human message in TTY | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 141 | `src/Cli.test.ts:2484` | env | env with defaults works when var is unset | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 142 | `src/Cli.test.ts:2501` | env | --help shows environment variables section | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 143 | `src/Cli.test.ts:2537` | env | --help shows (set) for env vars present in process.env | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 144 | `src/Cli.test.ts:2586` | env | --help respects env source override for set display | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 145 | `src/Cli.test.ts:2609` | env | --llms json includes schema.env | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 146 | `src/Cli.test.ts:2639` | env | --llms markdown includes environment variables table | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 147 | `src/Cli.test.ts:2655` | env | env coerces boolean and number values | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 148 | `src/Cli.test.ts:2675` | built-in commands | bare completions shows help | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 149 | `src/Cli.test.ts:2682` | built-in commands | completions --help shows help | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 150 | `src/Cli.test.ts:2690` | built-in commands | bare mcp shows help with subcommands | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 151 | `src/Cli.test.ts:2699` | built-in commands | mcp --help shows help with subcommands | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 152 | `src/Cli.test.ts:2707` | built-in commands | mcp add --help shows options | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 153 | `src/Cli.test.ts:2717` | built-in commands | bare skills shows help with subcommands | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 154 | `src/Cli.test.ts:2726` | built-in commands | skills --help shows help with subcommands | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 155 | `src/Cli.test.ts:2734` | built-in commands | skills typo suggests add | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 156 | `src/Cli.test.ts:2744` | built-in commands | mcp typo suggests add | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 157 | `src/Cli.test.ts:2753` | built-in commands | skills add --help shows options | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 158 | `src/Cli.test.ts:2762` | built-in commands | skills list --help shows description | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 159 | `src/Cli.test.ts:2771` | built-in commands | skills ls resolves to list | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 160 | `src/Cli.test.ts:2779` | built-in commands | skills list shows skills with install status | cli_builtins_test.go, completions_test.go, syncmcp_test.go, skill_sync_test.go |
| 161 | `src/Cli.test.ts:2806` | skills staleness | includes skills CTA when stale | cli_skills_staleness_test.go |
| 162 | `src/Cli.test.ts:2816` | skills staleness | uses displayName for stale skills CTA when invoked directly | cli_skills_staleness_test.go |
| 163 | `src/Cli.test.ts:2841` | skills staleness | merges skills CTA with command CTA | cli_skills_staleness_test.go |
| 164 | `src/Cli.test.ts:2856` | skills staleness | does not warn when hash matches | cli_skills_staleness_test.go |
| 165 | `src/Cli.test.ts:2866` | skills staleness | does not warn when no hash stored | cli_skills_staleness_test.go |
| 166 | `src/Cli.test.ts:2875` | skills staleness | does not warn when skills are not installed | cli_skills_staleness_test.go |
| 167 | `src/Cli.test.ts:2885` | skills staleness | does not warn for skills add | cli_skills_staleness_test.go |
| 168 | `src/Cli.test.ts:2894` | skills staleness | does not warn for --help | cli_skills_staleness_test.go |
| 169 | `src/Cli.test.ts:2912` | outputPolicy | default (all): displays data in human mode | output_policy_test.go |
| 170 | `src/Cli.test.ts:2920` | outputPolicy | agent-only on command: suppresses data in human mode | output_policy_test.go |
| 171 | `src/Cli.test.ts:2928` | outputPolicy | agent-only on command: still outputs in agent mode (--json) | output_policy_test.go |
| 172 | `src/Cli.test.ts:2936` | outputPolicy | agent-only on root CLI: inherited by commands | output_policy_test.go |
| 173 | `src/Cli.test.ts:2944` | outputPolicy | agent-only on group: inherited by child commands | output_policy_test.go |
| 174 | `src/Cli.test.ts:2954` | outputPolicy | command overrides group outputPolicy | output_policy_test.go |
| 175 | `src/Cli.test.ts:2964` | outputPolicy | agent-only suppresses streaming chunks in human mode | output_policy_test.go |
| 176 | `src/Cli.test.ts:2978` | outputPolicy | agent-only still shows errors in human mode | output_policy_test.go |
| 177 | `src/Cli.test.ts:2991` | outputPolicy | agent-only still shows CTAs in human mode | output_policy_test.go |
| 178 | `src/Cli.test.ts:3005` | outputPolicy | agent-only suppresses data when TTY | output_policy_test.go |
| 179 | `src/Cli.test.ts:3014` | outputPolicy | agent-only still displays data when not TTY (piped) | output_policy_test.go |
| 180 | `src/Cli.test.ts:3023` | outputPolicy | all displays data regardless of TTY | output_policy_test.go |
| 181 | `src/Cli.test.ts:3036` | outputPolicy | agent-only streaming suppresses when TTY, outputs when piped | output_policy_test.go |
| 182 | `src/Cli.test.ts:3054` | outputPolicy | streaming respects CLI-level default format json | output_policy_test.go |
| 183 | `src/Cli.test.ts:3069` | outputPolicy | streaming respects CLI-level default format jsonl | output_policy_test.go |
| 184 | `src/Cli.test.ts:3083` | outputPolicy | e2e: realistic multi-level CLI with mixed policies | output_policy_test.go |
| 185 | `src/Cli.test.ts:3147` | outputPolicy | e2e: middleware runs in order around handler | output_policy_test.go |
| 186 | `src/Cli.test.ts:3172` | outputPolicy | e2e: middleware can short-circuit by not calling next | output_policy_test.go |
| 187 | `src/Cli.test.ts:3189` | outputPolicy | e2e: group-scoped middleware only runs for group commands | output_policy_test.go |
| 188 | `src/Cli.test.ts:3221` | outputPolicy | e2e: vars with defaults and middleware set() | output_policy_test.go |
| 189 | `src/Cli.test.ts:3243` | outputPolicy | e2e: middleware does not run for --help | output_policy_test.go |
| 190 | `src/Cli.test.ts:3259` | outputPolicy | e2e: middleware receives parsed CLI-level env | cli_middleware_test.go |
| 191 | `src/Cli.test.ts:3277` | outputPolicy | e2e: CLI-level env validation error before middleware runs | cli_middleware_test.go |
| 192 | `src/Cli.test.ts:3291` | outputPolicy | e2e: per-command middleware receives parsed CLI-level env | cli_middleware_test.go |
| 193 | `src/Cli.test.ts:3311` | outputPolicy | e2e: CLI-level env available without middleware | cli_middleware_test.go |
| 194 | `src/Cli.test.ts:3321` | outputPolicy | e2e: middleware context has correct agent and command | cli_middleware_test.go |
| 195 | `src/Cli.test.ts:3334` | outputPolicy | e2e: middleware and run context expose format metadata | cli_middleware_test.go |
| 196 | `src/Cli.test.ts:3371` | outputPolicy | e2e: middleware works with streaming handlers | cli_middleware_test.go |
| 197 | `src/Cli.test.ts:3394` | outputPolicy | e2e: middleware errors propagate through catch | cli_middleware_test.go |
| 198 | `src/Cli.test.ts:3407` | outputPolicy | e2e: per-command middleware runs after root middleware | cli_middleware_test.go |
| 199 | `src/Cli.test.ts:3442` | outputPolicy | e2e: per-command middleware composes with group middleware | cli_middleware_test.go |
| 200 | `src/Cli.test.ts:3468` | outputPolicy | e2e: per-command middleware can short-circuit | cli_middleware_test.go |
| 201 | `src/Cli.test.ts:3483` | outputPolicy | e2e: middleware error() short-circuits before run() | cli_middleware_test.go |
| 202 | `src/Cli.test.ts:3501` | outputPolicy | e2e: middleware error() with CTA | cli_middleware_test.go |
| 203 | `src/Cli.test.ts:3521` | outputPolicy | e2e: agent-only with streaming and error in nested group | output_policy_test.go |
| 204 | `src/Cli.test.ts:3560` |  | --llms scoped to leaf command | cli_llms_test.go |
| 205 | `src/Cli.test.ts:3571` |  | --llms scoped to group | cli_llms_test.go |
| 206 | `src/Cli.test.ts:3585` |  | --help on root with rootCommand shows command help with subcommands | help_test.go, cli_routing_test.go |
| 207 | `src/Cli.test.ts:3599` |  | streaming: generator yields error in incremental mode | cli_stream_test.go |
| 208 | `src/Cli.test.ts:3614` |  | streaming: generator yields error in jsonl mode | cli_stream_test.go |
| 209 | `src/Cli.test.ts:3629` |  | streaming: generator yields error in buffered mode | cli_stream_test.go |
| 210 | `src/Cli.test.ts:3643` |  | streaming: generator throws in buffered mode | cli_stream_test.go |
| 211 | `src/Cli.test.ts:3657` |  | streaming: generator returns error in buffered mode | cli_stream_test.go |
| 212 | `src/Cli.test.ts:3671` |  | c.error({ exitCode }) uses custom exit code | cli_exit_code_test.go |
| 213 | `src/Cli.test.ts:3688` |  | c.error() without exitCode defaults to 1 | cli_exit_code_test.go |
| 214 | `src/Cli.test.ts:3705` |  | middleware c.error({ exitCode }) uses custom exit code | cli_exit_code_test.go |
| 215 | `src/Cli.test.ts:3721` |  | thrown IncurError with exitCode uses custom exit code | cli_exit_code_test.go |
| 216 | `src/Cli.test.ts:3739` |  | streaming: c.error({ exitCode }) in yield uses custom exit code | cli_exit_code_test.go, cli_stream_test.go |
| 217 | `src/Cli.test.ts:3753` |  | deprecated short flag emits warning | cli_output_test.go |
| 218 | `src/Cli.test.ts:3773` |  | --llms includes hint in skill output | cli_llms_test.go |
| 219 | `src/Cli.test.ts:3788` | fetch | command with fetch: GET /users | fetch_test.go, cli_http_test.go |
| 220 | `src/Cli.test.ts:3802` | fetch | GET with query params | fetch_test.go, cli_http_test.go |
| 221 | `src/Cli.test.ts:3815` | fetch | GET /users/:id via path segments | fetch_test.go, cli_http_test.go |
| 222 | `src/Cli.test.ts:3827` | fetch | POST with -X and -d | fetch_test.go, cli_http_test.go |
| 223 | `src/Cli.test.ts:3839` | fetch | implicit POST with --body | fetch_test.go, cli_http_test.go |
| 224 | `src/Cli.test.ts:3851` | fetch | DELETE with --method | fetch_test.go, cli_http_test.go |
| 225 | `src/Cli.test.ts:3863` | fetch | error response → exit code 1 | fetch_test.go, cli_http_test.go |
| 226 | `src/Cli.test.ts:3872` | fetch | --format json | fetch_test.go, cli_http_test.go |
| 227 | `src/Cli.test.ts:3880` | fetch | --full-output includes request/response meta | fetch_test.go, cli_http_test.go |
| 228 | `src/Cli.test.ts:3891` | fetch | native + fetch commands coexist | fetch_test.go, cli_http_test.go |
| 229 | `src/Cli.test.ts:3901` | fetch | root-level fetch | fetch_test.go, cli_http_test.go |
| 230 | `src/Cli.test.ts:3912` | fetch | root-level fetch with typo of known command → did you mean | fetch_test.go, cli_http_test.go |
| 231 | `src/Cli.test.ts:3921` | fetch | root-level fetch with no args → root path | fetch_test.go, cli_http_test.go |
| 232 | `src/Cli.test.ts:3928` | fetch | --help on fetch command | fetch_test.go, cli_http_test.go |
| 233 | `src/Cli.test.ts:3940` | fetch | text response | fetch_test.go, cli_http_test.go |
| 234 | `src/Cli.test.ts:3948` | fetch | middleware runs before fetch handler | fetch_test.go, cli_http_test.go |
| 235 | `src/Cli.test.ts:3960` | fetch | fetch command appears in --llms | fetch_test.go, cli_http_test.go |
| 236 | `src/Cli.test.ts:3970` | fetch | fetch command appears in --help root | fetch_test.go, cli_http_test.go |
| 237 | `src/Cli.test.ts:3982` | --filter-output | selects specific keys | filter_test.go, cli_output_test.go |
| 238 | `src/Cli.test.ts:3997` | --filter-output | returns scalar for single key | filter_test.go, cli_output_test.go |
| 239 | `src/Cli.test.ts:4012` | --filter-output | dot notation filters nested keys | filter_test.go, cli_output_test.go |
| 240 | `src/Cli.test.ts:4027` | --filter-output | array slice | filter_test.go, cli_output_test.go |
| 241 | `src/Cli.test.ts:4041` | --filter-output | works with --format json | filter_test.go, cli_output_test.go |
| 242 | `src/Cli.test.ts:4062` | fetch | GET /health → 200 | fetch_test.go, cli_http_test.go |
| 243 | `src/Cli.test.ts:4082` | fetch | GET /unknown → 404 | fetch_test.go, cli_http_test.go |
| 244 | `src/Cli.test.ts:4103` | fetch | GET /helath → 404 with suggestion | fetch_test.go, cli_http_test.go |
| 245 | `src/Cli.test.ts:4111` | fetch | GET / with root command → 200 | fetch_test.go, cli_http_test.go |
| 246 | `src/Cli.test.ts:4130` | fetch | GET / without root command → 404 | fetch_test.go, cli_http_test.go |
| 247 | `src/Cli.test.ts:4151` | fetch | GET search params → options | fetch_test.go, cli_http_test.go |
| 248 | `src/Cli.test.ts:4175` | fetch | POST body → options | fetch_test.go, cli_http_test.go |
| 249 | `src/Cli.test.ts:4204` | fetch | trailing path segments → positional args | fetch_test.go, cli_http_test.go |
| 250 | `src/Cli.test.ts:4227` | fetch | nested command resolution | fetch_test.go, cli_http_test.go |
| 251 | `src/Cli.test.ts:4249` | fetch | validation error → 400 | fetch_test.go, cli_http_test.go |
| 252 | `src/Cli.test.ts:4261` | fetch | thrown error → 500 | fetch_test.go, cli_http_test.go |
| 253 | `src/Cli.test.ts:4286` | fetch | async generator → NDJSON streaming response | fetch_test.go, cli_http_test.go |
| 254 | `src/Cli.test.ts:4328` | fetch | middleware sets var → command sees it | fetch_test.go, cli_http_test.go |
| 255 | `src/Cli.test.ts:4356` | fetch | middleware error → error response | fetch_test.go, cli_http_test.go |
| 256 | `src/Cli.test.ts:4380` | fetch | fetch gateway → forwards request | fetch_test.go, cli_http_test.go |
| 257 | `src/Cli.test.ts:4399` | fetch | group middleware runs for nested commands | fetch_test.go, cli_http_test.go |
| 258 | `src/Cli.test.ts:4432` | fetch | cli-level env schema is parsed | fetch_test.go, cli_http_test.go |
| 259 | `src/Cli.test.ts:4447` | fetch | retryable error is propagated | fetch_test.go, cli_http_test.go |
| 260 | `src/Cli.test.ts:4457` | fetch | cta block is propagated | fetch_test.go, cli_http_test.go |
| 261 | `src/Cli.test.ts:4525` | fetch / mcp over http | POST /mcp with initialize → valid MCP response | cli_http_test.go, mcp_test.go |
| 262 | `src/Cli.test.ts:4553` | fetch / mcp over http | POST /mcp with tools/list → returns registered tools | cli_http_test.go, mcp_test.go |
| 263 | `src/Cli.test.ts:4584` | fetch / mcp over http | POST /mcp with tools/call → executes command | cli_http_test.go, mcp_test.go |
| 264 | `src/Cli.test.ts:4612` | fetch / mcp over http | non-/mcp paths still route to command API | cli_http_test.go, mcp_test.go |
| 265 | `src/Cli.test.ts:4632` | displayName | defaults to name when argv[1] is not an alias | cli_alias_display_test.go, cli_skills_staleness_test.go |
| 266 | `src/Cli.test.ts:4644` | displayName | resolves alias from argv[1] | cli_alias_display_test.go, cli_skills_staleness_test.go |
| 267 | `src/Cli.test.ts:4656` | displayName | falls back to name when argv[1] is undefined | cli_alias_display_test.go, cli_skills_staleness_test.go |
| 268 | `src/Cli.test.ts:4668` | displayName | available in middleware context | cli_alias_display_test.go, cli_skills_staleness_test.go |
| 269 | `src/Cli.test.ts:4686` | displayName | available in root run context | cli_alias_display_test.go, cli_skills_staleness_test.go |
| 270 | `src/Cli.test.ts:4697` | displayName | cta commands use displayName | cli_alias_display_test.go, cli_skills_staleness_test.go |
| 271 | `src/Cli.test.ts:4711` |  | --format rejects invalid format values | cli_output_test.go |
| 272 | `src/Cli.test.ts:4721` |  | --token-limit with non-numeric value errors | cli_output_test.go |
| 273 | `src/Cli.test.ts:4731` |  | --token-offset with non-numeric value errors | cli_output_test.go |
| 274 | `src/Cli.test.ts:4750` | command aliases | resolves canonical command name | cli_alias_display_test.go, completions_test.go |
| 275 | `src/Cli.test.ts:4755` | command aliases | resolves alias name | cli_alias_display_test.go, completions_test.go |
| 276 | `src/Cli.test.ts:4760` | command aliases | resolves short alias name | cli_alias_display_test.go, completions_test.go |
| 277 | `src/Cli.test.ts:4765` | command aliases | root help does not show aliases | cli_alias_display_test.go, completions_test.go |
| 278 | `src/Cli.test.ts:4777` | command aliases | command help shows aliases line | cli_alias_display_test.go, completions_test.go |
| 279 | `src/Cli.test.ts:4782` | command aliases | aliases work inside command groups | cli_alias_display_test.go, completions_test.go |
| 280 | `src/Cli.test.ts:4793` | command aliases | did-you-mean suggests aliases | cli_alias_display_test.go, completions_test.go |
| 281 | `src/Cli.test.ts:4798` | command aliases | root CLI aliases register as command aliases | cli_alias_display_test.go, completions_test.go |
| 282 | `src/e2e.test.ts:26` | routing | top-level command | cli_routing_test.go, cli_alias_display_test.go |
| 283 | `src/e2e.test.ts:34` | routing | group command | cli_routing_test.go, cli_alias_display_test.go |
| 284 | `src/e2e.test.ts:42` | routing | nested group command (3 levels deep) | cli_routing_test.go, cli_alias_display_test.go |
| 285 | `src/e2e.test.ts:52` | routing | mounted leaf CLI as single command | cli_routing_test.go, cli_alias_display_test.go |
| 286 | `src/e2e.test.ts:62` | routing | mounted leaf CLI with args | cli_routing_test.go, cli_alias_display_test.go |
| 287 | `src/e2e.test.ts:71` | routing | unknown top-level command | cli_routing_test.go, cli_alias_display_test.go |
| 288 | `src/e2e.test.ts:85` | routing | unknown top-level command shows human error in TTY | cli_routing_test.go, cli_alias_display_test.go |
| 289 | `src/e2e.test.ts:99` | routing | unknown subcommand lists available | cli_routing_test.go, cli_alias_display_test.go |
| 290 | `src/e2e.test.ts:113` | routing | unknown nested subcommand | cli_routing_test.go, cli_alias_display_test.go |
| 291 | `src/e2e.test.ts:129` | args and options | positional args in order | parser_test.go, cli_routing_test.go |
| 292 | `src/e2e.test.ts:137` | args and options | --flag value form | parser_test.go, cli_routing_test.go |
| 293 | `src/e2e.test.ts:145` | args and options | stacked short aliases (-up value) | parser_test.go, cli_routing_test.go |
| 294 | `src/e2e.test.ts:153` | args and options | multiple options combined | parser_test.go, cli_routing_test.go |
| 295 | `src/e2e.test.ts:161` | args and options | --no-flag negation for booleans | parser_test.go, cli_routing_test.go |
| 296 | `src/e2e.test.ts:173` | args and options | array option collects multiple values | parser_test.go, cli_routing_test.go |
| 297 | `src/e2e.test.ts:194` | args and options | number coercion from argv strings | parser_test.go, cli_routing_test.go |
| 298 | `src/e2e.test.ts:208` | args and options | enum validation fails for invalid value | parser_test.go, cli_routing_test.go |
| 299 | `src/e2e.test.ts:215` | args and options | missing required arg fails validation | parser_test.go, cli_routing_test.go |
| 300 | `src/e2e.test.ts:221` | args and options | missing required arg shows human error in TTY | parser_test.go, cli_routing_test.go |
| 301 | `src/e2e.test.ts:229` | args and options | unknown flag returns error | parser_test.go, cli_routing_test.go |
| 302 | `src/e2e.test.ts:239` | args and options | unknown flag shows human error in TTY | parser_test.go, cli_routing_test.go |
| 303 | `src/e2e.test.ts:252` | output formats | default TOON format | formatter_test.go, cli_output_test.go, tokens_test.go |
| 304 | `src/e2e.test.ts:261` | output formats | --format json | formatter_test.go, cli_output_test.go, tokens_test.go |
| 305 | `src/e2e.test.ts:271` | output formats | --json shorthand | formatter_test.go, cli_output_test.go, tokens_test.go |
| 306 | `src/e2e.test.ts:281` | output formats | --format yaml | formatter_test.go, cli_output_test.go, tokens_test.go |
| 307 | `src/e2e.test.ts:289` | output formats | CLI-level default format | formatter_test.go, cli_output_test.go, tokens_test.go |
| 308 | `src/e2e.test.ts:301` | output formats | command-level default format | formatter_test.go, cli_output_test.go, tokens_test.go |
| 309 | `src/e2e.test.ts:313` | output formats | command-level format overrides CLI-level | formatter_test.go, cli_output_test.go, tokens_test.go |
| 310 | `src/e2e.test.ts:325` | output formats | --format flag overrides command-level default | formatter_test.go, cli_output_test.go, tokens_test.go |
| 311 | `src/e2e.test.ts:335` | output formats | --full-output full envelope | formatter_test.go, cli_output_test.go, tokens_test.go |
| 312 | `src/e2e.test.ts:348` | output formats | --full-output --format json full envelope | formatter_test.go, cli_output_test.go, tokens_test.go |
| 313 | `src/e2e.test.ts:364` | output formats | nested command path in full-output meta | formatter_test.go, cli_output_test.go, tokens_test.go |
| 314 | `src/e2e.test.ts:392` | undefined output | void command produces no output in human mode | formatter_test.go, cli_output_test.go, tokens_test.go |
| 315 | `src/e2e.test.ts:398` | undefined output | void command produces no output with --format json | formatter_test.go, cli_output_test.go, tokens_test.go |
| 316 | `src/e2e.test.ts:403` | undefined output | void command produces no output with --format yaml | formatter_test.go, cli_output_test.go, tokens_test.go |
| 317 | `src/e2e.test.ts:408` | undefined output | void command shows envelope with --full-output | formatter_test.go, cli_output_test.go, tokens_test.go |
| 318 | `src/e2e.test.ts:423` | --token-limit and --token-offset | --token-limit truncates output | formatter_test.go, cli_output_test.go, tokens_test.go |
| 319 | `src/e2e.test.ts:431` | --token-limit and --token-offset | --token-offset skips beginning of output | formatter_test.go, cli_output_test.go, tokens_test.go |
| 320 | `src/e2e.test.ts:440` | --token-limit and --token-offset | --token-limit and --token-offset together for pagination | formatter_test.go, cli_output_test.go, tokens_test.go |
| 321 | `src/e2e.test.ts:455` | --token-limit and --token-offset | no truncation when output fits within limit | formatter_test.go, cli_output_test.go, tokens_test.go |
| 322 | `src/e2e.test.ts:463` | --token-limit and --token-offset | works with --full-output | formatter_test.go, cli_output_test.go, tokens_test.go |
| 323 | `src/e2e.test.ts:487` | --token-limit and --token-offset | --full-output includes meta.nextOffset when truncated | formatter_test.go, cli_output_test.go, tokens_test.go |
| 324 | `src/e2e.test.ts:500` | --token-limit and --token-offset | --full-output omits meta.nextOffset when not truncated | formatter_test.go, cli_output_test.go, tokens_test.go |
| 325 | `src/e2e.test.ts:513` | --token-limit and --token-offset | --token-offset only | formatter_test.go, cli_output_test.go, tokens_test.go |
| 326 | `src/e2e.test.ts:524` | --token-count | outputs token count instead of data | formatter_test.go, cli_output_test.go, tokens_test.go |
| 327 | `src/e2e.test.ts:529` | --token-count | works with --format json | formatter_test.go, cli_output_test.go, tokens_test.go |
| 328 | `src/e2e.test.ts:534` | --token-count | works with --filter-output | formatter_test.go, cli_output_test.go, tokens_test.go |
| 329 | `src/e2e.test.ts:546` | error handling | thrown Error shows structured error | errors_test.go, cli_routing_test.go, cli_cta_test.go, cli_exit_code_test.go |
| 330 | `src/e2e.test.ts:556` | error handling | thrown Error shows human error in TTY | errors_test.go, cli_routing_test.go, cli_cta_test.go, cli_exit_code_test.go |
| 331 | `src/e2e.test.ts:567` | error handling | IncurError preserves code and retryable | errors_test.go, cli_routing_test.go, cli_cta_test.go, cli_exit_code_test.go |
| 332 | `src/e2e.test.ts:579` | error handling | error() sentinel returns error envelope | errors_test.go, cli_routing_test.go, cli_cta_test.go, cli_exit_code_test.go |
| 333 | `src/e2e.test.ts:612` | error handling | IncurError in nested command | errors_test.go, cli_routing_test.go, cli_cta_test.go, cli_exit_code_test.go |
| 334 | `src/e2e.test.ts:630` | error handling | validation error includes field errors | errors_test.go, cli_routing_test.go, cli_cta_test.go, cli_exit_code_test.go |
| 335 | `src/e2e.test.ts:638` | error handling | command not found returns error envelope | errors_test.go, cli_routing_test.go, cli_cta_test.go, cli_exit_code_test.go |
| 336 | `src/e2e.test.ts:670` | error handling | error envelope respects --format json | errors_test.go, cli_routing_test.go, cli_cta_test.go, cli_exit_code_test.go |
| 337 | `src/e2e.test.ts:683` | cta | ok() with string CTAs | cli_cta_test.go, cli_skills_staleness_test.go |
| 338 | `src/e2e.test.ts:703` | cta | ok() with object CTAs including descriptions | cli_cta_test.go, cli_skills_staleness_test.go |
| 339 | `src/e2e.test.ts:728` | cta | error() with CTA | cli_cta_test.go, cli_skills_staleness_test.go |
| 340 | `src/e2e.test.ts:748` | cta | plain return omits CTA | cli_cta_test.go, cli_skills_staleness_test.go |
| 341 | `src/e2e.test.ts:753` | cta | dynamic CTA list from data | cli_cta_test.go, cli_skills_staleness_test.go |
| 342 | `src/e2e.test.ts:781` | async | async handler resolves | command_test.go, cli_routing_test.go (Go handler equivalent) |
| 343 | `src/e2e.test.ts:791` | streaming | default streams toon per chunk (human) | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 344 | `src/e2e.test.ts:800` | streaming | default streams toon per chunk (--full-output) | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 345 | `src/e2e.test.ts:809` | streaming | --format json buffers all chunks | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 346 | `src/e2e.test.ts:823` | streaming | --format json --full-output buffers with envelope | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 347 | `src/e2e.test.ts:844` | streaming | plain text streams as lines | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 348 | `src/e2e.test.ts:853` | streaming | plain text streams as jsonl chunks | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 349 | `src/e2e.test.ts:864` | streaming | --format jsonl explicit | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 350 | `src/e2e.test.ts:875` | streaming | ok() CTA in jsonl done record | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 351 | `src/e2e.test.ts:894` | streaming | ok() CTA shows after toon stream | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 352 | `src/e2e.test.ts:902` | streaming | error() mid-stream in jsonl | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 353 | `src/e2e.test.ts:922` | streaming | error() mid-stream in toon | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 354 | `src/e2e.test.ts:929` | streaming | thrown error mid-stream in jsonl | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 355 | `src/e2e.test.ts:949` | streaming | thrown error mid-stream in toon | cli_stream_test.go, output_policy_test.go, mcp_test.go, cli_http_test.go |
| 356 | `src/e2e.test.ts:958` | help | root help (no args) | cli_routing_test.go, help_test.go, incur_test.go |
| 357 | `src/e2e.test.ts:1005` | help | --help on root | cli_routing_test.go, help_test.go, incur_test.go |
| 358 | `src/e2e.test.ts:1010` | help | group help (no subcommand) | cli_routing_test.go, help_test.go, incur_test.go |
| 359 | `src/e2e.test.ts:1037` | help | nested group help | cli_routing_test.go, help_test.go, incur_test.go |
| 360 | `src/e2e.test.ts:1064` | help | --help on leaf command | cli_routing_test.go, help_test.go, incur_test.go |
| 361 | `src/e2e.test.ts:1090` | help | --help includes examples | cli_routing_test.go, help_test.go, incur_test.go |
| 362 | `src/e2e.test.ts:1122` | help | --help on group shows group help | cli_routing_test.go, help_test.go, incur_test.go |
| 363 | `src/e2e.test.ts:1129` | help | --version | cli_routing_test.go, help_test.go, incur_test.go |
| 364 | `src/e2e.test.ts:1137` | help | --help takes precedence over --version | cli_routing_test.go, help_test.go, incur_test.go |
| 365 | `src/e2e.test.ts:1145` | --llms-full | json manifest lists all leaf commands sorted | cli_llms_test.go, skill_test.go |
| 366 | `src/e2e.test.ts:1180` | --llms-full | manifest includes schema.args and schema.options separately | cli_llms_test.go, skill_test.go |
| 367 | `src/e2e.test.ts:1210` | --llms-full | manifest includes schema.output | cli_llms_test.go, skill_test.go |
| 368 | `src/e2e.test.ts:1257` | --llms-full | manifest omits schema when no schemas defined | cli_llms_test.go, skill_test.go |
| 369 | `src/e2e.test.ts:1263` | --llms-full | scoped --llms-full to group | cli_llms_test.go, skill_test.go |
| 370 | `src/e2e.test.ts:1275` | --llms-full | scoped --llms-full to nested group | cli_llms_test.go, skill_test.go |
| 371 | `src/e2e.test.ts:1293` | --llms-full | default --llms-full outputs markdown | cli_llms_test.go, skill_test.go |
| 372 | `src/e2e.test.ts:1300` | --llms-full | --llms-full markdown includes argument tables | cli_llms_test.go, skill_test.go |
| 373 | `src/e2e.test.ts:1306` | --llms-full | --llms-full markdown includes options tables | cli_llms_test.go, skill_test.go |
| 374 | `src/e2e.test.ts:1312` | --llms-full | --llms-full json includes examples on commands | cli_llms_test.go, skill_test.go |
| 375 | `src/e2e.test.ts:1335` | --llms-full | --llms-full json omits examples when not defined | cli_llms_test.go, skill_test.go |
| 376 | `src/e2e.test.ts:1341` | --llms-full | --llms-full markdown includes examples section | cli_llms_test.go, skill_test.go |
| 377 | `src/e2e.test.ts:1348` | --llms-full | --llms-full markdown includes output tables | cli_llms_test.go, skill_test.go |
| 378 | `src/e2e.test.ts:1353` | --llms-full | --llms-full --format yaml | cli_llms_test.go, skill_test.go |
| 379 | `src/e2e.test.ts:1360` | --llms | outputs compact markdown table with all commands | cli_llms_test.go, skill_test.go |
| 380 | `src/e2e.test.ts:1399` | --llms | json manifest has name + description only, no schema/examples | cli_llms_test.go, skill_test.go |
| 381 | `src/e2e.test.ts:1506` | --llms | scoped to group | cli_llms_test.go, skill_test.go |
| 382 | `src/e2e.test.ts:1524` | --llms | scoped to nested group | cli_llms_test.go, skill_test.go |
| 383 | `src/e2e.test.ts:1542` | --llms | --llms --format yaml | cli_llms_test.go, skill_test.go |
| 384 | `src/e2e.test.ts:1601` | typegen | generates correct .d.ts for entire CLI | typegen_test.go |
| 385 | `src/e2e.test.ts:1639` | composition | multiple groups on same parent | cli_routing_test.go, cli_alias_display_test.go |
| 386 | `src/e2e.test.ts:1655` | composition | deeply nested deploy commands work alongside siblings | cli_routing_test.go, cli_alias_display_test.go |
| 387 | `src/e2e.test.ts:1668` | composition | leaf CLI mounted alongside groups | cli_routing_test.go, cli_alias_display_test.go |
| 388 | `src/e2e.test.ts:1684` | composition | create with single options object | cli_routing_test.go, cli_alias_display_test.go |
| 389 | `src/e2e.test.ts:1719` | root command with subcommands | runs root handler with no args | cli_routing_test.go, cli_alias_display_test.go |
| 390 | `src/e2e.test.ts:1728` | root command with subcommands | runs root handler with positional args | cli_routing_test.go, cli_alias_display_test.go |
| 391 | `src/e2e.test.ts:1737` | root command with subcommands | subcommand takes precedence | cli_routing_test.go, cli_alias_display_test.go |
| 392 | `src/e2e.test.ts:1745` | root command with subcommands | --help shows root usage and subcommands | cli_routing_test.go, cli_alias_display_test.go |
| 393 | `src/e2e.test.ts:1780` | root command with subcommands | subcommand --help shows subcommand help | cli_routing_test.go, cli_alias_display_test.go |
| 394 | `src/e2e.test.ts:1789` | edge cases | command with only options (no args) | cli_routing_test.go, cli_alias_display_test.go |
| 395 | `src/e2e.test.ts:1821` | edge cases | command with only args (no options) | cli_routing_test.go, cli_alias_display_test.go |
| 396 | `src/e2e.test.ts:1838` | edge cases | command with no schemas at all | cli_routing_test.go, cli_alias_display_test.go |
| 397 | `src/e2e.test.ts:1847` | edge cases | optional arg can be omitted | cli_routing_test.go, cli_alias_display_test.go |
| 398 | `src/e2e.test.ts:1858` | edge cases | --force passes through to handler | cli_routing_test.go, cli_alias_display_test.go |
| 399 | `src/e2e.test.ts:1875` | edge cases | flag order does not matter | cli_routing_test.go, cli_alias_display_test.go |
| 400 | `src/e2e.test.ts:1903` | edge cases | empty argv on router shows help | cli_routing_test.go, cli_alias_display_test.go |
| 401 | `src/e2e.test.ts:1911` | env | env vars passed to handler | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 402 | `src/e2e.test.ts:1920` | env | env defaults applied when var is unset | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 403 | `src/e2e.test.ts:1929` | env | --help shows env vars section | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 404 | `src/e2e.test.ts:1959` | env | --llms-full json includes schema.env | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 405 | `src/e2e.test.ts:1977` | env | --llms-full markdown includes env vars table | parser_test.go, cli_middleware_test.go, cli_llms_test.go, skill_test.go |
| 406 | `src/e2e.test.ts:2000` | skills staleness | includes skills CTA when stale | cli_skills_staleness_test.go |
| 407 | `src/e2e.test.ts:2008` | skills staleness | no warning when skills hash matches | cli_skills_staleness_test.go |
| 408 | `src/e2e.test.ts:2019` | skills staleness | no warning on first use (no hash stored) | cli_skills_staleness_test.go |
| 409 | `src/e2e.test.ts:2026` | skills staleness | no warning when skills are not installed | cli_skills_staleness_test.go |
| 410 | `src/e2e.test.ts:2034` | skills staleness | no warning for --llms | cli_skills_staleness_test.go |
| 411 | `src/e2e.test.ts:2040` | skills staleness | no warning for --mcp | cli_skills_staleness_test.go |
| 412 | `src/e2e.test.ts:2050` | middleware | onion execution order around handler | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 413 | `src/e2e.test.ts:2057` | middleware | vars: defaults initialize, middleware overrides with set() | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 414 | `src/e2e.test.ts:2067` | middleware | vars: full-output envelope includes var data | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 415 | `src/e2e.test.ts:2075` | middleware | group-scoped middleware runs after root middleware | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 416 | `src/e2e.test.ts:2082` | middleware | group middleware does not run for non-group commands | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 417 | `src/e2e.test.ts:2089` | middleware | middleware wraps streaming handlers | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 418 | `src/e2e.test.ts:2098` | middleware | middleware errors propagate as command errors | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 419 | `src/e2e.test.ts:2106` | middleware | middleware does not run for --help | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 420 | `src/e2e.test.ts:2113` | middleware | middleware does not run for --llms | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 421 | `src/e2e.test.ts:2120` | middleware | middleware does not run for --version | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 422 | `src/e2e.test.ts:2127` | middleware | middleware does not run for command --help | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 423 | `src/e2e.test.ts:2134` | middleware | short-circuit: middleware that does not call next() prevents handler | middleware_test.go, cli_middleware_test.go, mcp_test.go |
| 424 | `src/e2e.test.ts:2155` | deprecated flags | emits stderr warning when deprecated flag is used in TTY mode | cli_output_test.go, help_test.go, schema_test.go |
| 425 | `src/e2e.test.ts:2175` | deprecated flags | does not emit stderr warning for non-deprecated flags | cli_output_test.go, help_test.go, schema_test.go |
| 426 | `src/e2e.test.ts:2195` | deprecated flags | does not emit stderr warning in agent mode (non-TTY) | cli_output_test.go, help_test.go, schema_test.go |
| 427 | `src/e2e.test.ts:2214` | fetch gateway | routes to fetch handler | fetch_test.go, openapi_test.go |
| 428 | `src/e2e.test.ts:2222` | fetch gateway | path segments map to URL path | fetch_test.go, openapi_test.go |
| 429 | `src/e2e.test.ts:2227` | fetch gateway | path segments with dynamic params | fetch_test.go, openapi_test.go |
| 430 | `src/e2e.test.ts:2236` | fetch gateway | query params from --key value | fetch_test.go, openapi_test.go |
| 431 | `src/e2e.test.ts:2249` | fetch gateway | POST with -X and -d | fetch_test.go, openapi_test.go |
| 432 | `src/e2e.test.ts:2265` | fetch gateway | implicit POST with --body | fetch_test.go, openapi_test.go |
| 433 | `src/e2e.test.ts:2274` | fetch gateway | DELETE with --method | fetch_test.go, openapi_test.go |
| 434 | `src/e2e.test.ts:2283` | fetch gateway | error response produces error envelope | fetch_test.go, openapi_test.go |
| 435 | `src/e2e.test.ts:2293` | fetch gateway | text response | fetch_test.go, openapi_test.go |
| 436 | `src/e2e.test.ts:2301` | fetch gateway | --format json | fetch_test.go, openapi_test.go |
| 437 | `src/e2e.test.ts:2306` | fetch gateway | --full-output wraps in envelope | fetch_test.go, openapi_test.go |
| 438 | `src/e2e.test.ts:2321` | fetch gateway | --help shows curl-style flags | fetch_test.go, openapi_test.go |
| 439 | `src/e2e.test.ts:2330` | fetch gateway | appears in root --help | fetch_test.go, openapi_test.go |
| 440 | `src/e2e.test.ts:2336` | fetch gateway | appears in --llms | fetch_test.go, openapi_test.go |
| 441 | `src/e2e.test.ts:2342` | fetch gateway | coexists with native commands | fetch_test.go, openapi_test.go |
| 442 | `src/e2e.test.ts:2349` | fetch gateway | streaming NDJSON response | fetch_test.go, openapi_test.go |
| 443 | `src/e2e.test.ts:2358` | fetch gateway | streaming NDJSON --format json buffers all chunks | fetch_test.go, openapi_test.go |
| 444 | `src/e2e.test.ts:2363` | fetch gateway | streaming NDJSON --format jsonl | fetch_test.go, openapi_test.go |
| 445 | `src/e2e.test.ts:2383` | fetch api | GET /ping → 200 with data | cli_http_test.go |
| 446 | `src/e2e.test.ts:2402` | fetch api | GET /unknown → 404 | cli_http_test.go |
| 447 | `src/e2e.test.ts:2422` | fetch api | GET / without root command → 404 | cli_http_test.go |
| 448 | `src/e2e.test.ts:2442` | fetch api | GET with query params → options | cli_http_test.go |
| 449 | `src/e2e.test.ts:2464` | fetch api | POST with JSON body → options | cli_http_test.go |
| 450 | `src/e2e.test.ts:2501` | fetch api | trailing path segments → positional args | cli_http_test.go |
| 451 | `src/e2e.test.ts:2529` | fetch api | nested command (3 levels deep) | cli_http_test.go |
| 452 | `src/e2e.test.ts:2551` | fetch api | thrown error → 500 | cli_http_test.go |
| 453 | `src/e2e.test.ts:2571` | fetch api | IncurError → 500 with code | cli_http_test.go |
| 454 | `src/e2e.test.ts:2593` | fetch api | validation error → 400 | cli_http_test.go |
| 455 | `src/e2e.test.ts:2601` | fetch api | async generator → NDJSON streaming | cli_http_test.go |
| 456 | `src/e2e.test.ts:2635` | fetch api | fetch gateway → forwards request | cli_http_test.go |
| 457 | `src/e2e.test.ts:2653` | fetch api | middleware sets var → command sees it | cli_http_test.go |
| 458 | `src/e2e.test.ts:2673` | fetch api | middleware error → error response | cli_http_test.go |
| 459 | `src/e2e.test.ts:2729` | fetch api / mcp over http | initialize → returns server info and capabilities | cli_http_test.go, mcp_test.go |
| 460 | `src/e2e.test.ts:2757` | fetch api / mcp over http | tools/list → lists all registered tools | cli_http_test.go, mcp_test.go |
| 461 | `src/e2e.test.ts:2798` | fetch api / mcp over http | tools/call → executes command and returns result | cli_http_test.go, mcp_test.go |
| 462 | `src/e2e.test.ts:2828` | fetch api / mcp over http | tools/call with nested command | cli_http_test.go, mcp_test.go |
| 463 | `src/e2e.test.ts:2858` | fetch api / mcp over http | tools/call with error → isError true | cli_http_test.go, mcp_test.go |
| 464 | `src/e2e.test.ts:2884` | fetch api / mcp over http | tools/call with no-args command | cli_http_test.go, mcp_test.go |
| 465 | `src/e2e.test.ts:2906` | fetch api / mcp over http | tools/call with streaming command | cli_http_test.go, mcp_test.go |
| 466 | `src/e2e.test.ts:2925` | fetch api / mcp over http | non-/mcp paths still work alongside MCP | cli_http_test.go, mcp_test.go |
| 467 | `src/e2e.test.ts:2957` | .well-known/skills | GET /.well-known/skills/index.json returns skill index | cli_http_test.go |
| 468 | `src/e2e.test.ts:2995` | .well-known/skills | GET /.well-known/skills/{name}/SKILL.md returns skill markdown | cli_http_test.go |
| 469 | `src/e2e.test.ts:3015` | .well-known/skills | GET /.well-known/skills/unknown/SKILL.md → 404 | cli_http_test.go |
| 470 | `src/e2e.test.ts:3021` | .well-known/skills | GET /.well-known/skills/unknown-path → 404 | cli_http_test.go |
| 471 | `src/internal/dereference.test.ts:6` | dereference | resolves basic $ref | internal/dereference_test.go |
| 472 | `src/internal/dereference.test.ts:39` | dereference | resolves nested $ref (ref target contains another ref) | internal/dereference_test.go |
| 473 | `src/internal/dereference.test.ts:59` | dereference | handles circular $ref without infinite loop | internal/dereference_test.go |
| 474 | `src/internal/dereference.test.ts:82` | dereference | resolves multiple refs to same target (shares identity) | internal/dereference_test.go |
| 475 | `src/internal/dereference.test.ts:93` | dereference | resolves $ref in arrays | internal/dereference_test.go |
| 476 | `src/internal/dereference.test.ts:103` | dereference | handles deeply nested path | internal/dereference_test.go |
| 477 | `src/internal/dereference.test.ts:112` | dereference | handles JSON Pointer escaping (~0 for ~, ~1 for /) | internal/dereference_test.go |
| 478 | `src/internal/dereference.test.ts:121` | dereference | throws on unresolvable $ref | internal/dereference_test.go |
| 479 | `src/internal/dereference.test.ts:126` | dereference | passes through primitives unchanged | internal/dereference_test.go |
| 480 | `src/internal/dereference.test.ts:133` | dereference | does not mutate original object | internal/dereference_test.go |
| 481 | `src/internal/dereference.test.ts:143` | dereference | resolves $ref: "#" to root | internal/dereference_test.go |
| 482 | `src/internal/dereference.test.ts:149` | dereference | realistic OpenAPI spec with shared parameter and request body refs | internal/dereference_test.go |
| 483 | `src/internal/dereference.test.ts:222` | dereference | mutual circular refs | internal/dereference_test.go |
| 484 | `src/internal/dereference.test.ts:244` | dereference | $ref target is a primitive (string) | internal/dereference_test.go |
| 485 | `src/internal/dereference.test.ts:253` | dereference | $ref target is a primitive (number) | internal/dereference_test.go |
| 486 | `src/internal/dereference.test.ts:262` | dereference | $ref target is null | internal/dereference_test.go |
| 487 | `src/internal/dereference.test.ts:271` | dereference | $ref target is an array | internal/dereference_test.go |
| 488 | `src/internal/dereference.test.ts:280` | dereference | $ref to array element by index | internal/dereference_test.go |
| 489 | `src/internal/dereference.test.ts:289` | dereference | chain of refs (A -> B -> C) | internal/dereference_test.go |
| 490 | `src/internal/dereference.test.ts:300` | dereference | triple circular (A -> B -> C -> A) | internal/dereference_test.go |
| 491 | `src/internal/dereference.test.ts:318` | dereference | $ref with sibling properties (OpenAPI 3.1 style) | internal/dereference_test.go |
| 492 | `src/internal/dereference.test.ts:336` | dereference | root is an array | internal/dereference_test.go |
| 493 | `src/internal/dereference.test.ts:342` | dereference | empty object | internal/dereference_test.go |
| 494 | `src/internal/dereference.test.ts:346` | dereference | $ref "#/" resolves to root | internal/dereference_test.go |
| 495 | `src/internal/dereference.test.ts:352` | dereference | falsy primitive targets (false, 0, empty string) | internal/dereference_test.go |
| 496 | `src/internal/dereference.test.ts:365` | dereference | $ref target is an empty array | internal/dereference_test.go |
| 497 | `src/internal/dereference.test.ts:374` | dereference | $ref target is an empty object | internal/dereference_test.go |
| 498 | `src/internal/dereference.test.ts:383` | dereference | chained ref to primitive (A -> B -> string) | internal/dereference_test.go |
| 499 | `src/internal/dereference.test.ts:394` | dereference | $ref with non-string value is treated as normal object | internal/dereference_test.go |
| 500 | `src/internal/dereference.test.ts:400` | dereference | $ref that does not start with # is left as-is | internal/dereference_test.go |
| 501 | `src/internal/dereference.test.ts:406` | dereference | $ref inside array inside a $ref target | internal/dereference_test.go |
| 502 | `src/internal/dereference.test.ts:428` | dereference | allOf/oneOf/anyOf with $ref items | internal/dereference_test.go |
| 503 | `src/internal/dereference.test.ts:448` | dereference | $ref inside deeply nested arrays | internal/dereference_test.go |
| 504 | `src/internal/dereference.test.ts:457` | dereference | circular ref inside an array (items ref self) | internal/dereference_test.go |
| 505 | `src/internal/dereference.test.ts:479` | dereference | $ref target is a boolean true | internal/dereference_test.go |
| 506 | `src/internal/dereference.test.ts:488` | dereference | same $ref used in different subtrees resolves identically | internal/dereference_test.go |
| 507 | `src/internal/dereference.test.ts:500` | dereference | ref target with array value containing refs | internal/dereference_test.go |
| 508 | `src/internal/dereference.test.ts:515` | dereference | root object is itself a $ref (self-referential) | internal/dereference_test.go |
| 509 | `src/internal/dereference.test.ts:524` | dereference | non-local $ref is preserved (not resolved) | internal/dereference_test.go |
| 510 | `src/internal/dereference.test.ts:536` | dereference | $ref target contains a non-local $ref (preserved after deref) | internal/dereference_test.go |
| 511 | `src/internal/dereference.test.ts:550` | dereference | forward reference (A uses B, B defined after A) | internal/dereference_test.go |
| 512 | `src/internal/dereference.test.ts:564` | dereference | deep chain of refs (A -> B -> C -> D -> E -> value) | internal/dereference_test.go |
| 513 | `src/internal/dereference.test.ts:576` | dereference | deep chain of refs to array | internal/dereference_test.go |
| 514 | `src/internal/dereference.test.ts:586` | dereference | combined ~0 and ~1 escaping in same pointer segment | internal/dereference_test.go |
| 515 | `src/internal/dereference.test.ts:595` | dereference | $ref to nested value inside a ref target | internal/dereference_test.go |
| 516 | `src/internal/dereference.test.ts:611` | dereference | multiple independent circular cycles | internal/dereference_test.go |
| 517 | `src/internal/dereference.test.ts:631` | dereference | object with constructor/toString keys (no prototype issues) | internal/dereference_test.go |
| 518 | `src/internal/dereference.test.ts:642` | dereference | ref to boolean nested inside object | internal/dereference_test.go |
| 519 | `src/internal/dereference.test.ts:653` | dereference | array of $refs to different types | internal/dereference_test.go |
| 520 | `src/internal/dereference.test.ts:670` | dereference | circular ref where first encounter is NOT via $ref | internal/dereference_test.go |
| 521 | `src/Parser.test.ts:4` | parse | returns empty args and options when no schemas | parser_test.go, command_test.go, cli_routing_test.go |
| 522 | `src/Parser.test.ts:8` | parse | parses positional args in schema key order | parser_test.go, command_test.go, cli_routing_test.go |
| 523 | `src/Parser.test.ts:15` | parse | parses --flag value options | parser_test.go, command_test.go, cli_routing_test.go |
| 524 | `src/Parser.test.ts:22` | parse | parses --flag=value syntax | parser_test.go, command_test.go, cli_routing_test.go |
| 525 | `src/Parser.test.ts:29` | parse | parses -f value short aliases | parser_test.go, command_test.go, cli_routing_test.go |
| 526 | `src/Parser.test.ts:37` | parse | parses --verbose as true | parser_test.go, command_test.go, cli_routing_test.go |
| 527 | `src/Parser.test.ts:44` | parse | parses --no-verbose as false | parser_test.go, command_test.go, cli_routing_test.go |
| 528 | `src/Parser.test.ts:51` | parse | parses repeated flags as array | parser_test.go, command_test.go, cli_routing_test.go |
| 529 | `src/Parser.test.ts:58` | parse | coerces string to number | parser_test.go, command_test.go, cli_routing_test.go |
| 530 | `src/Parser.test.ts:65` | parse | coerces string to boolean | parser_test.go, command_test.go, cli_routing_test.go |
| 531 | `src/Parser.test.ts:72` | parse | applies default values for missing options | parser_test.go, command_test.go, cli_routing_test.go |
| 532 | `src/Parser.test.ts:79` | parse | allows optional fields to be omitted | parser_test.go, command_test.go, cli_routing_test.go |
| 533 | `src/Parser.test.ts:86` | parse | throws ParseError on unknown flags | parser_test.go, command_test.go, cli_routing_test.go |
| 534 | `src/Parser.test.ts:94` | parse | throws ValidationError on missing required positional args | parser_test.go, command_test.go, cli_routing_test.go |
| 535 | `src/Parser.test.ts:102` | parse | throws ValidationError on enum mismatch | parser_test.go, command_test.go, cli_routing_test.go |
| 536 | `src/Parser.test.ts:110` | parse | captures missing metadata for missing positional args | parser_test.go, command_test.go, cli_routing_test.go |
| 537 | `src/Parser.test.ts:127` | parse | captures metadata for invalid option values | parser_test.go, command_test.go, cli_routing_test.go |
| 538 | `src/Parser.test.ts:144` | parse | stacks boolean short aliases (-vD) | parser_test.go, command_test.go, cli_routing_test.go |
| 539 | `src/Parser.test.ts:155` | parse | last flag in stack takes a value (-vDf json) | parser_test.go, command_test.go, cli_routing_test.go |
| 540 | `src/Parser.test.ts:167` | parse | throws ParseError for non-boolean mid-stack | parser_test.go, command_test.go, cli_routing_test.go |
| 541 | `src/Parser.test.ts:179` | parse | throws ParseError when last flag in stack is missing a value | parser_test.go, command_test.go, cli_routing_test.go |
| 542 | `src/Parser.test.ts:191` | parse | single boolean short alias still works (-v) | parser_test.go, command_test.go, cli_routing_test.go |
| 543 | `src/Parser.test.ts:199` | parse | throws ParseError for unknown alias in stack | parser_test.go, command_test.go, cli_routing_test.go |
| 544 | `src/Parser.test.ts:210` | parse | detects boolean through nested optional+default | parser_test.go, command_test.go, cli_routing_test.go |
| 545 | `src/Parser.test.ts:217` | parse | detects array through z.optional() | parser_test.go, command_test.go, cli_routing_test.go |
| 546 | `src/Parser.test.ts:224` | parse | detects array through z.default() | parser_test.go, command_test.go, cli_routing_test.go |
| 547 | `src/Parser.test.ts:231` | parse | count defaults to 0 when flag not provided | parser_test.go, command_test.go, cli_routing_test.go |
| 548 | `src/Parser.test.ts:238` | parse | count single flag increments to 1 | parser_test.go, command_test.go, cli_routing_test.go |
| 549 | `src/Parser.test.ts:245` | parse | count repeated flags increment | parser_test.go, command_test.go, cli_routing_test.go |
| 550 | `src/Parser.test.ts:252` | parse | count stacked alias increments | parser_test.go, command_test.go, cli_routing_test.go |
| 551 | `src/Parser.test.ts:260` | parse | count mixed stacking with boolean | parser_test.go, command_test.go, cli_routing_test.go |
| 552 | `src/Parser.test.ts:271` | parse | count .describe() works | parser_test.go, command_test.go, cli_routing_test.go |
| 553 | `src/Parser.test.ts:281` | parse | parses positional args and options together | parser_test.go, command_test.go, cli_routing_test.go |
| 554 | `src/Parser.test.ts:290` | parse | applies config defaults when argv omits an option | parser_test.go, command_test.go, cli_routing_test.go |
| 555 | `src/Parser.test.ts:298` | parse | argv overrides config defaults | parser_test.go, command_test.go, cli_routing_test.go |
| 556 | `src/Parser.test.ts:306` | parse | argv arrays replace config arrays | parser_test.go, command_test.go, cli_routing_test.go |
| 557 | `src/Parser.test.ts:314` | parse | kebab-case config keys map to camelCase schema names | parser_test.go, command_test.go, cli_routing_test.go |
| 558 | `src/Parser.test.ts:322` | parse | throws ParseError on unknown config option keys | parser_test.go, command_test.go, cli_routing_test.go |
| 559 | `src/Parser.test.ts:331` | parse | throws ValidationError for invalid config defaults when argv does not override them | parser_test.go, command_test.go, cli_routing_test.go |
| 560 | `src/Parser.test.ts:340` | parse | argv overrides invalid config defaults | parser_test.go, command_test.go, cli_routing_test.go |
| 561 | `src/Parser.test.ts:348` | parse | defaults with no options schema throws on non-empty defaults | parser_test.go, command_test.go, cli_routing_test.go |
| 562 | `src/Parser.test.ts:356` | parse | defaults with no options schema and empty defaults is a no-op | parser_test.go, command_test.go, cli_routing_test.go |
| 563 | `src/Parser.test.ts:361` | parse | config array defaults are used when argv omits the option | parser_test.go, command_test.go, cli_routing_test.go |
| 564 | `src/Parser.test.ts:369` | parse | refined option schemas validate only the merged winning values | parser_test.go, command_test.go, cli_routing_test.go |
| 565 | `src/Completions.test.ts:122` | complete | suggests subcommands at root | completions_test.go, cli_builtins_test.go |
| 566 | `src/Completions.test.ts:132` | complete | filters subcommands by prefix | completions_test.go, cli_builtins_test.go |
| 567 | `src/Completions.test.ts:139` | complete | suggests group subcommands | completions_test.go, cli_builtins_test.go |
| 568 | `src/Completions.test.ts:148` | complete | suggests options for leaf command | completions_test.go, cli_builtins_test.go |
| 569 | `src/Completions.test.ts:158` | complete | filters options by prefix | completions_test.go, cli_builtins_test.go |
| 570 | `src/Completions.test.ts:165` | complete | suggests short aliases | completions_test.go, cli_builtins_test.go |
| 571 | `src/Completions.test.ts:173` | complete | suggests enum values for options | completions_test.go, cli_builtins_test.go |
| 572 | `src/Completions.test.ts:186` | complete | filters enum values by prefix | completions_test.go, cli_builtins_test.go |
| 573 | `src/Completions.test.ts:198` | complete | returns empty for non-enum option value | completions_test.go, cli_builtins_test.go |
| 574 | `src/Completions.test.ts:210` | complete | includes descriptions | completions_test.go, cli_builtins_test.go |
| 575 | `src/Completions.test.ts:218` | complete | marks groups with noSpace | completions_test.go, cli_builtins_test.go |
| 576 | `src/Completions.test.ts:235` | format | bash: vertical tab separated values only | completions_test.go, cli_builtins_test.go |
| 577 | `src/Completions.test.ts:239` | format | zsh: value:description newline separated | completions_test.go, cli_builtins_test.go |
| 578 | `src/Completions.test.ts:243` | format | fish: value\\tdescription newline separated | completions_test.go, cli_builtins_test.go |
| 579 | `src/Completions.test.ts:249` | format | zsh: escapes colons in values | completions_test.go, cli_builtins_test.go |
| 580 | `src/Completions.test.ts:254` | format | nushell: outputs JSON array of records | completions_test.go, cli_builtins_test.go |
| 581 | `src/Completions.test.ts:263` | format | nushell: omits description when not present | completions_test.go, cli_builtins_test.go |
| 582 | `src/Completions.test.ts:267` | format | bash: appends \\x01 sentinel for noSpace candidates | completions_test.go, cli_builtins_test.go |
| 583 | `src/Completions.test.ts:274` | register | bash: generates complete -F script with nospace support | completions_test.go, cli_builtins_test.go |
| 584 | `src/Completions.test.ts:283` | register | bash: exports completion env vars to the CLI subprocess | completions_test.go, cli_builtins_test.go |
| 585 | `src/Completions.test.ts:302` | register | zsh: generates compdef script | completions_test.go, cli_builtins_test.go |
| 586 | `src/Completions.test.ts:310` | register | zsh: exports completion env vars to the CLI subprocess | completions_test.go, cli_builtins_test.go |
| 587 | `src/Completions.test.ts:330` | register | fish: generates complete command | completions_test.go, cli_builtins_test.go |
| 588 | `src/Completions.test.ts:337` | register | fish: passes completion env vars to the CLI subprocess | completions_test.go, cli_builtins_test.go |
| 589 | `src/Completions.test.ts:353` | register | nushell: generates external completer closure | completions_test.go, cli_builtins_test.go |
| 590 | `src/Completions.test.ts:363` | completions built-in command | outputs bash hook script | completions_test.go, cli_builtins_test.go |
| 591 | `src/Completions.test.ts:370` | completions built-in command | outputs zsh hook script | completions_test.go, cli_builtins_test.go |
| 592 | `src/Completions.test.ts:376` | completions built-in command | outputs fish hook script | completions_test.go, cli_builtins_test.go |
| 593 | `src/Completions.test.ts:382` | completions built-in command | outputs nushell hook script | completions_test.go, cli_builtins_test.go |
| 594 | `src/Completions.test.ts:389` | completions built-in command | shows help with --help | completions_test.go, cli_builtins_test.go |
| 595 | `src/Completions.test.ts:409` | completions built-in command | shows help on missing shell argument | completions_test.go, cli_builtins_test.go |
| 596 | `src/Completions.test.ts:415` | completions built-in command | errors on unknown shell | completions_test.go, cli_builtins_test.go |
| 597 | `src/Completions.test.ts:438` | aliases | completions fish outputs registration for all names | completions_test.go, cli_builtins_test.go |
| 598 | `src/Completions.test.ts:446` | aliases | completions bash outputs registration for all names | completions_test.go, cli_builtins_test.go |
| 599 | `src/Completions.test.ts:454` | aliases | completions zsh outputs registration for all names | completions_test.go, cli_builtins_test.go |
| 600 | `src/Completions.test.ts:462` | aliases | COMPLETE env var registers all names | completions_test.go, cli_builtins_test.go |
| 601 | `src/Completions.test.ts:472` | serve integration | COMPLETE=bash with no words outputs registration script | completions_test.go, cli_builtins_test.go |
| 602 | `src/Completions.test.ts:478` | serve integration | COMPLETE=bash with words outputs candidates | completions_test.go, cli_builtins_test.go |
| 603 | `src/Completions.test.ts:489` | serve integration | COMPLETE=bash includes built-in commands at root | completions_test.go, cli_builtins_test.go |
| 604 | `src/Completions.test.ts:500` | serve integration | COMPLETE=bash suggests add for skills subcommand | completions_test.go, cli_builtins_test.go |
| 605 | `src/Completions.test.ts:511` | serve integration | COMPLETE=bash suggests add for mcp subcommand | completions_test.go, cli_builtins_test.go |
| 606 | `src/Completions.test.ts:520` | serve integration | COMPLETE=zsh with words outputs candidates in zsh format | completions_test.go, cli_builtins_test.go |
| 607 | `src/Completions.test.ts:534` | serve integration | COMPLETE=fish with words outputs tab-separated candidates | completions_test.go, cli_builtins_test.go |
| 608 | `src/Fetch.test.ts:7` | parseArgv | bare tokens → path segments | fetch_test.go, cli_http_test.go |
| 609 | `src/Fetch.test.ts:12` | parseArgv | empty argv → root path | fetch_test.go, cli_http_test.go |
| 610 | `src/Fetch.test.ts:17` | parseArgv | single token | fetch_test.go, cli_http_test.go |
| 611 | `src/Fetch.test.ts:22` | parseArgv | default method is GET | fetch_test.go, cli_http_test.go |
| 612 | `src/Fetch.test.ts:27` | parseArgv | -X sets method | fetch_test.go, cli_http_test.go |
| 613 | `src/Fetch.test.ts:32` | parseArgv | --method sets method | fetch_test.go, cli_http_test.go |
| 614 | `src/Fetch.test.ts:37` | parseArgv | default POST when body present | fetch_test.go, cli_http_test.go |
| 615 | `src/Fetch.test.ts:42` | parseArgv | -d sets body | fetch_test.go, cli_http_test.go |
| 616 | `src/Fetch.test.ts:48` | parseArgv | --data sets body | fetch_test.go, cli_http_test.go |
| 617 | `src/Fetch.test.ts:53` | parseArgv | explicit method overrides body default | fetch_test.go, cli_http_test.go |
| 618 | `src/Fetch.test.ts:58` | parseArgv | -H sets header | fetch_test.go, cli_http_test.go |
| 619 | `src/Fetch.test.ts:63` | parseArgv | --header sets header | fetch_test.go, cli_http_test.go |
| 620 | `src/Fetch.test.ts:68` | parseArgv | multiple headers | fetch_test.go, cli_http_test.go |
| 621 | `src/Fetch.test.ts:74` | parseArgv | unknown --key value → query params | fetch_test.go, cli_http_test.go |
| 622 | `src/Fetch.test.ts:80` | parseArgv | --key=value → query params | fetch_test.go, cli_http_test.go |
| 623 | `src/Fetch.test.ts:85` | parseArgv | --method as last token throws missing value error | fetch_test.go, cli_http_test.go |
| 624 | `src/Fetch.test.ts:89` | parseArgv | -X as last token throws missing value error | fetch_test.go, cli_http_test.go |
| 625 | `src/Fetch.test.ts:93` | parseArgv | --header as last token throws missing value error | fetch_test.go, cli_http_test.go |
| 626 | `src/Fetch.test.ts:97` | parseArgv | --limit as last token throws missing value error | fetch_test.go, cli_http_test.go |
| 627 | `src/Fetch.test.ts:101` | parseArgv | unknown short flag does not swallow the next token | fetch_test.go, cli_http_test.go |
| 628 | `src/Fetch.test.ts:106` | parseArgv | mixed tokens, flags, and query params | fetch_test.go, cli_http_test.go |
| 629 | `src/Fetch.test.ts:128` | buildRequest | builds GET request with path | fetch_test.go, cli_http_test.go |
| 630 | `src/Fetch.test.ts:134` | buildRequest | builds request with query params | fetch_test.go, cli_http_test.go |
| 631 | `src/Fetch.test.ts:140` | buildRequest | builds POST request with body | fetch_test.go, cli_http_test.go |
| 632 | `src/Fetch.test.ts:145` | buildRequest | builds request with headers | fetch_test.go, cli_http_test.go |
| 633 | `src/Fetch.test.ts:152` | parseResponse | parses JSON response | fetch_test.go, cli_http_test.go |
| 634 | `src/Fetch.test.ts:163` | parseResponse | parses text response | fetch_test.go, cli_http_test.go |
| 635 | `src/Fetch.test.ts:169` | parseResponse | error status → ok: false | fetch_test.go, cli_http_test.go |
| 636 | `src/Fetch.test.ts:182` | round-trip with Hono | GET /users | fetch_test.go, cli_http_test.go |
| 637 | `src/Fetch.test.ts:191` | round-trip with Hono | GET /users?limit=5 | fetch_test.go, cli_http_test.go |
| 638 | `src/Fetch.test.ts:200` | round-trip with Hono | GET /users/:id | fetch_test.go, cli_http_test.go |
| 639 | `src/Fetch.test.ts:209` | round-trip with Hono | POST /users with body | fetch_test.go, cli_http_test.go |
| 640 | `src/Fetch.test.ts:219` | round-trip with Hono | POST /users with implicit method | fetch_test.go, cli_http_test.go |
| 641 | `src/Fetch.test.ts:228` | round-trip with Hono | DELETE /users/:id | fetch_test.go, cli_http_test.go |
| 642 | `src/Fetch.test.ts:237` | round-trip with Hono | GET /health | fetch_test.go, cli_http_test.go |
| 643 | `src/Fetch.test.ts:246` | round-trip with Hono | GET /error → 404 | fetch_test.go, cli_http_test.go |
| 644 | `src/Fetch.test.ts:256` | round-trip with Hono | GET /text → plain text | fetch_test.go, cli_http_test.go |
| 645 | `src/Fetch.test.ts:265` | round-trip with Hono | custom headers pass through | fetch_test.go, cli_http_test.go |
| 646 | `src/Fetch.test.ts:274` | round-trip with Hono | streaming NDJSON response | fetch_test.go, cli_http_test.go |
| 647 | `src/Openapi.test.ts:36` | generateCommands | generates command entries from spec | openapi_test.go |
| 648 | `src/Openapi.test.ts:45` | generateCommands | command has description from summary | openapi_test.go |
| 649 | `src/Openapi.test.ts:51` | generateCommands | coerced number params preserve description | openapi_test.go |
| 650 | `src/Openapi.test.ts:67` | cli integration | GET /users via operationId | openapi_test.go |
| 651 | `src/Openapi.test.ts:72` | cli integration | GET /users?limit=5 via options | openapi_test.go |
| 652 | `src/Openapi.test.ts:84` | cli integration | GET /users/:id via positional arg | openapi_test.go |
| 653 | `src/Openapi.test.ts:93` | cli integration | POST /users via createUser with body options | openapi_test.go |
| 654 | `src/Openapi.test.ts:102` | cli integration | DELETE /users/:id via deleteUser | openapi_test.go |
| 655 | `src/Openapi.test.ts:111` | cli integration | GET /health via healthCheck | openapi_test.go |
| 656 | `src/Openapi.test.ts:119` | cli integration | --help on api shows subcommands | openapi_test.go |
| 657 | `src/Openapi.test.ts:128` | cli integration | --help on specific command shows typed args/options | openapi_test.go |
| 658 | `src/Openapi.test.ts:134` | cli integration | --help on createUser shows body options | openapi_test.go |
| 659 | `src/Openapi.test.ts:140` | cli integration | --format json | openapi_test.go |
| 660 | `src/Openapi.test.ts:145` | cli integration | --full-output wraps in envelope | openapi_test.go |
| 661 | `src/Openapi.test.ts:159` | cli integration | missing required path param shows validation error | openapi_test.go |
| 662 | `src/Openapi.test.ts:173` | @hono/zod-openapi integration | GET /users via listUsers | openapi_test.go |
| 663 | `src/Openapi.test.ts:178` | @hono/zod-openapi integration | GET /users?limit=5 | openapi_test.go |
| 664 | `src/Openapi.test.ts:190` | @hono/zod-openapi integration | GET /users/:id via getUser | openapi_test.go |
| 665 | `src/Openapi.test.ts:199` | @hono/zod-openapi integration | POST /users via createUser | openapi_test.go |
| 666 | `src/Openapi.test.ts:208` | @hono/zod-openapi integration | DELETE /users/:id via deleteUser | openapi_test.go |
| 667 | `src/Openapi.test.ts:217` | @hono/zod-openapi integration | GET /health via healthCheck | openapi_test.go |
| 668 | `src/Openapi.test.ts:225` | @hono/zod-openapi integration | --help shows operationId commands | openapi_test.go |
| 669 | `src/Openapi.test.ts:235` | @hono/zod-openapi integration | --help on getUser shows path param | openapi_test.go |
| 670 | `src/Openapi.test.ts:240` | @hono/zod-openapi integration | --help on createUser shows body options | openapi_test.go |
| 671 | `src/Openapi.test.ts:245` | @hono/zod-openapi integration | --help on updateUser shows path param and body options | openapi_test.go |
| 672 | `src/Openapi.test.ts:252` | @hono/zod-openapi integration | --format json | openapi_test.go |
| 673 | `src/Openapi.test.ts:257` | @hono/zod-openapi integration | --full-output wraps in envelope | openapi_test.go |
| 674 | `src/Openapi.test.ts:271` | @hono/zod-openapi integration | missing required path param shows validation error | openapi_test.go |
| 675 | `src/Openapi.test.ts:276` | @hono/zod-openapi integration | PUT /users/:id with path param + body options | openapi_test.go |
| 676 | `src/Openapi.test.ts:285` | @hono/zod-openapi integration | PUT /users/:id with optional boolean body option | openapi_test.go |
| 677 | `src/Openapi.test.ts:303` | @hono/zod-openapi integration | query param coercion with zod-openapi generated spec | openapi_test.go |
| 678 | `src/Openapi.test.ts:317` | basePath | fetch gateway prepends basePath to request path | openapi_test.go |
| 679 | `src/Openapi.test.ts:326` | basePath | fetch gateway basePath with query params | openapi_test.go |
| 680 | `src/Openapi.test.ts:335` | basePath | fetch gateway basePath with POST | openapi_test.go |
| 681 | `src/Openapi.test.ts:345` | basePath | openapi with basePath prepends to spec paths | openapi_test.go |
| 682 | `src/Openapi.test.ts:355` | basePath | openapi basePath with path params | openapi_test.go |
| 683 | `src/Openapi.test.ts:369` | basePath | openapi basePath with body options | openapi_test.go |
| 684 | `src/Openapi.test.ts:380` | basePath | openapi basePath with health check | openapi_test.go |
| 685 | `src/Skill.test.ts:3` |  | generates skill file with frontmatter and heading | skill_test.go, skill_sync_test.go |
| 686 | `src/Skill.test.ts:12` |  | includes arguments table | skill_test.go, skill_sync_test.go |
| 687 | `src/Skill.test.ts:33` |  | includes options table | skill_test.go, skill_sync_test.go |
| 688 | `src/Skill.test.ts:58` |  | prepends **Deprecated.** to deprecated option descriptions | skill_test.go, skill_sync_test.go |
| 689 | `src/Skill.test.ts:73` |  | includes output schema | skill_test.go, skill_sync_test.go |
| 690 | `src/Skill.test.ts:94` |  | expands nested output schema | skill_test.go, skill_sync_test.go |
| 691 | `src/Skill.test.ts:125` |  | omits sections when not applicable | skill_test.go, skill_sync_test.go |
| 692 | `src/Skill.test.ts:132` |  | concatenates multiple commands | skill_test.go, skill_sync_test.go |
| 693 | `src/Skill.test.ts:149` | index | generates compact command index | skill_test.go, skill_sync_test.go |
| 694 | `src/Skill.test.ts:166` | index | uses brackets for optional args | skill_test.go, skill_sync_test.go |
| 695 | `src/Skill.test.ts:177` | index | handles commands without descriptions | skill_test.go, skill_sync_test.go |
| 696 | `src/Skill.test.ts:184` | hash | returns consistent hash for same commands | skill_test.go, skill_sync_test.go |
| 697 | `src/Skill.test.ts:192` | hash | changes when command is added | skill_test.go, skill_sync_test.go |
| 698 | `src/Skill.test.ts:201` | hash | changes when description changes | skill_test.go, skill_sync_test.go |
| 699 | `src/Skill.test.ts:207` | hash | changes when schema changes | skill_test.go, skill_sync_test.go |
| 700 | `src/Skill.test.ts:213` | hash | returns 16-char hex string | skill_test.go, skill_sync_test.go |
| 701 | `src/Skill.test.ts:220` | root command (no name) | generate renders root command without trailing space | skill_test.go, skill_sync_test.go |
| 702 | `src/Skill.test.ts:234` | root command (no name) | index renders root command signature without trailing space | skill_test.go, skill_sync_test.go |
| 703 | `src/Skill.test.ts:243` | root command (no name) | hash changes when root command is added | skill_test.go, skill_sync_test.go |
| 704 | `src/Skill.test.ts:266` | split | depth 0 returns single file | skill_test.go, skill_sync_test.go |
| 705 | `src/Skill.test.ts:278` | split | depth 1 groups by first segment with group frontmatter | skill_test.go, skill_sync_test.go |
| 706 | `src/Skill.test.ts:324` | split | depth 1 without group descriptions uses fallback hint | skill_test.go, skill_sync_test.go |
| 707 | `src/Skill.test.ts:329` | split | depth 2 groups by first two segments | skill_test.go, skill_sync_test.go |
| 708 | `src/Skill.test.ts:341` | split | shallow commands use available segments | skill_test.go, skill_sync_test.go |
| 709 | `src/Skill.test.ts:350` | split | description includes --help hint for depth 0 | skill_test.go, skill_sync_test.go |
| 710 | `src/Skill.test.ts:355` | split | description includes --help hint for depth 1 with groups | skill_test.go, skill_sync_test.go |
| 711 | `src/Skill.test.ts:361` | split | description includes --help hint for depth 2 | skill_test.go, skill_sync_test.go |
| 712 | `src/Skill.test.ts:366` | split | emits fallback description when no explicit descriptions exist | skill_test.go, skill_sync_test.go |
| 713 | `src/Skill.test.ts:371` | split | includes requires_bin in frontmatter | skill_test.go, skill_sync_test.go |
| 714 | `src/Skill.test.ts:376` | split | YAML-quotes description containing colon-space | skill_test.go, skill_sync_test.go |
| 715 | `src/Skill.test.ts:384` | split | no per-command frontmatter in split files | skill_test.go, skill_sync_test.go |
| 716 | `src/Skill.test.ts:393` | split | root command uses command description in frontmatter | skill_test.go, skill_sync_test.go |
| 717 | `src/Skill.test.ts:405` | split | single-command group uses command description in frontmatter | skill_test.go, skill_sync_test.go |
| 718 | `src/Skill.test.ts:412` | split | depth 1 creates separate file for root command | skill_test.go, skill_sync_test.go |
| 719 | `src/Skill.test.ts:431` | split | depth 0 includes root command in single file | skill_test.go, skill_sync_test.go |
| 720 | `src/Formatter.test.ts:5` | format | formats success envelope as TOON | formatter_test.go |
| 721 | `src/Formatter.test.ts:22` | format | formats error envelope as TOON | formatter_test.go |
| 722 | `src/Formatter.test.ts:40` | format | round-trips through TOON decode | formatter_test.go |
| 723 | `src/Formatter.test.ts:51` | format | formats as TOON (explicit) | formatter_test.go |
| 724 | `src/Formatter.test.ts:56` | format | formats as JSON | formatter_test.go |
| 725 | `src/Formatter.test.ts:65` | format | formats as YAML | formatter_test.go |
| 726 | `src/Formatter.test.ts:73` | format | defaults to TOON when no format specified | formatter_test.go |
| 727 | `src/Formatter.test.ts:78` | format | formats string value as-is | formatter_test.go |
| 728 | `src/Formatter.test.ts:84` | format | formats JSON object strings as JSON | formatter_test.go |
| 729 | `src/Formatter.test.ts:94` | format | formats number value | formatter_test.go |
| 730 | `src/Formatter.test.ts:99` | format | returns empty string for undefined | formatter_test.go |
| 731 | `src/Formatter.test.ts:106` | format | returns empty string for null | formatter_test.go |
| 732 | `src/Formatter.test.ts:115` | format md | formats flat object as key-value table | formatter_test.go |
| 733 | `src/Formatter.test.ts:125` | format md | formats array of objects as columnar table | formatter_test.go |
| 734 | `src/Formatter.test.ts:145` | format md | formats mixed top-level with headings | formatter_test.go |
| 735 | `src/Formatter.test.ts:160` | format md | formats nested objects with dot-delimited path heading | formatter_test.go |
| 736 | `src/Formatter.test.ts:172` | format md | formats deeply nested with multiple branches | formatter_test.go |
| 737 | `src/Formatter.test.ts:210` | format md | formats mixed scalars, arrays, and nested at top level | formatter_test.go |
| 738 | `src/Formatter.test.ts:248` | format md | formats single-key wrapper with array of objects | formatter_test.go |
| 739 | `src/Formatter.test.ts:270` | format md | formats top-level array of non-objects (lines 72-78) | formatter_test.go |
| 740 | `src/Formatter.test.ts:276` | format md | formats array of non-objects as stringified scalar (lines 73-78) | formatter_test.go |
| 741 | `src/Formatter.test.ts:285` | format md | formats non-scalar non-array-of-objects value in headings branch (line 101) | formatter_test.go |
| 742 | `src/Formatter.test.ts:295` | format md | formats single-entry flat object at root as kvTable (line 85) | formatter_test.go |
| 743 | `src/Formatter.test.ts:309` | format jsonl | single object outputs one JSON line | formatter_test.go |
| 744 | `src/Formatter.test.ts:314` | format jsonl | array outputs one JSON line per element | formatter_test.go |
| 745 | `src/Formatter.test.ts:322` | format jsonl | scalar value outputs JSON | formatter_test.go |
| 746 | `src/Cli.test-d.ts:5` |  | args in run() infers from args schema | typegen_test.go (Go typegen replacement for TS inference tests) |
| 747 | `src/Cli.test-d.ts:16` |  | options in run() infers from options schema | typegen_test.go (Go typegen replacement for TS inference tests) |
| 748 | `src/Cli.test-d.ts:30` |  | without schemas, run receives empty objects | typegen_test.go (Go typegen replacement for TS inference tests) |
| 749 | `src/Cli.test-d.ts:41` |  | output constrains run return type | typegen_test.go (Go typegen replacement for TS inference tests) |
| 750 | `src/Cli.test-d.ts:59` |  | alias keys are constrained to option keys | typegen_test.go (Go typegen replacement for TS inference tests) |
| 751 | `src/Cli.test-d.ts:75` |  | ok() data param is typed from output schema | typegen_test.go (Go typegen replacement for TS inference tests) |
| 752 | `src/Cli.test-d.ts:93` |  | Cta accepts string shorthand | typegen_test.go (Go typegen replacement for TS inference tests) |
| 753 | `src/Cli.test-d.ts:97` |  | Cta accepts object form | typegen_test.go (Go typegen replacement for TS inference tests) |
| 754 | `src/Cli.test-d.ts:101` |  | Cta narrows strings and objects to registered commands | typegen_test.go (Go typegen replacement for TS inference tests) |
| 755 | `src/Cli.test-d.ts:118` |  | vars are typed in run context | typegen_test.go (Go typegen replacement for TS inference tests) |
| 756 | `src/Cli.test-d.ts:130` |  | vars are typed in middleware set() | typegen_test.go (Go typegen replacement for TS inference tests) |
| 757 | `src/Cli.test-d.ts:141` |  | without vars, c.var is empty object | typegen_test.go (Go typegen replacement for TS inference tests) |
| 758 | `src/Cli.test-d.ts:150` |  | command() accumulates command types through chaining | typegen_test.go (Go typegen replacement for TS inference tests) |
| 759 | `src/Cli.test-d.ts:170` |  | middleware<typeof cli.vars>() infers vars types | typegen_test.go (Go typegen replacement for TS inference tests) |
| 760 | `src/Cli.test-d.ts:186` |  | middleware() without generic gives empty context | typegen_test.go (Go typegen replacement for TS inference tests) |
| 761 | `src/Cli.test-d.ts:195` |  | env is typed in middleware via .use() | typegen_test.go (Go typegen replacement for TS inference tests) |
| 762 | `src/Cli.test-d.ts:207` |  | without env, c.env is empty object in middleware | typegen_test.go (Go typegen replacement for TS inference tests) |
| 763 | `src/Cli.test-d.ts:213` |  | middleware<vars, env>() infers both vars and env types | typegen_test.go (Go typegen replacement for TS inference tests) |
| 764 | `src/Cli.test-d.ts:228` |  | middleware context has error() for short-circuiting | typegen_test.go (Go typegen replacement for TS inference tests) |
| 765 | `src/Cli.test-d.ts:250` |  | middleware error() returns never | typegen_test.go (Go typegen replacement for TS inference tests) |
| 766 | `src/Cli.test-d.ts:256` |  | c.error() accepts optional exitCode | typegen_test.go (Go typegen replacement for TS inference tests) |
| 767 | `src/Cli.test-d.ts:268` |  | env is typed in per-command middleware | typegen_test.go (Go typegen replacement for TS inference tests) |
| 768 | `src/Cli.test-d.ts:282` |  | run() context exposes format metadata | typegen_test.go (Go typegen replacement for TS inference tests) |
| 769 | `src/Cli.test-d.ts:293` |  | root run() context exposes displayName | typegen_test.go (Go typegen replacement for TS inference tests) |
| 770 | `src/Cli.test-d.ts:302` |  | create() accepts config-file defaults options | typegen_test.go (Go typegen replacement for TS inference tests) |
| 771 | `src/Help.test.ts:20` | redact: short secrets should not leak characters | 1-char secret is fully masked | help_test.go, cli_routing_test.go, incur_test.go |
| 772 | `src/Help.test.ts:25` | redact: short secrets should not leak characters | 2-char secret does not leak any character | help_test.go, cli_routing_test.go, incur_test.go |
| 773 | `src/Help.test.ts:30` | redact: short secrets should not leak characters | 3-char secret does not leak any character | help_test.go, cli_routing_test.go, incur_test.go |
| 774 | `src/Help.test.ts:35` | redact: short secrets should not leak characters | 4-char secret does not leak any character | help_test.go, cli_routing_test.go, incur_test.go |
| 775 | `src/Help.test.ts:42` | formatCommand | formats leaf command with args and options | help_test.go, cli_routing_test.go, incur_test.go |
| 776 | `src/Help.test.ts:78` | formatCommand | omits sections when no schemas | help_test.go, cli_routing_test.go, incur_test.go |
| 777 | `src/Help.test.ts:100` | formatCommand | formats optional args in brackets, required in angle brackets | help_test.go, cli_routing_test.go, incur_test.go |
| 778 | `src/Help.test.ts:129` | formatCommand | synopsis uses key name for non-union args and expanded values for enums | help_test.go, cli_routing_test.go, incur_test.go |
| 779 | `src/Help.test.ts:140` | formatCommand | shows count type in help for meta count | help_test.go, cli_routing_test.go, incur_test.go |
| 780 | `src/Help.test.ts:151` | formatCommand | omits value placeholders for boolean flag options | help_test.go, cli_routing_test.go, incur_test.go |
| 781 | `src/Help.test.ts:163` | formatCommand | omits value placeholders for aliased boolean flag options | help_test.go, cli_routing_test.go, incur_test.go |
| 782 | `src/Help.test.ts:176` | formatCommand | omits default false for boolean flag options | help_test.go, cli_routing_test.go, incur_test.go |
| 783 | `src/Help.test.ts:188` | formatCommand | shows default true for boolean flag options | help_test.go, cli_routing_test.go, incur_test.go |
| 784 | `src/Help.test.ts:200` | formatCommand | shows enum values for z.enum options | help_test.go, cli_routing_test.go, incur_test.go |
| 785 | `src/Help.test.ts:209` | formatCommand | shows literal values for z.union of z.literal options | help_test.go, cli_routing_test.go, incur_test.go |
| 786 | `src/Help.test.ts:220` | formatCommand | shows [deprecated] tag for deprecated options | help_test.go, cli_routing_test.go, incur_test.go |
| 787 | `src/Help.test.ts:232` | formatCommand | shows config global options when flag name is set | help_test.go, cli_routing_test.go, incur_test.go |
| 788 | `src/Help.test.ts:264` | formatRoot | formats root with command list | help_test.go, cli_routing_test.go, incur_test.go |
| 789 | `src/Help.test.ts:296` | formatRoot | formats root with no description | help_test.go, cli_routing_test.go, incur_test.go |
| 790 | `src/Help.test.ts:321` | formatRoot | formatRoot shows aliases | help_test.go, cli_routing_test.go, incur_test.go |
| 791 | `src/Help.test.ts:350` | formatRoot | formatCommand shows aliases | help_test.go, cli_routing_test.go, incur_test.go |
| 792 | `src/Help.test.ts:379` | formatRoot | formatRoot shows config global options when flag name is set | help_test.go, cli_routing_test.go, incur_test.go |
| 793 | `src/Mcp.test.ts:96` | Mcp | initialize responds with server info | mcp_test.go, cli_http_test.go |
| 794 | `src/Mcp.test.ts:106` | Mcp | initialize with 2025-03-26 protocol version | mcp_test.go, cli_http_test.go |
| 795 | `src/Mcp.test.ts:122` | Mcp | tools/list returns all leaf commands as tools | mcp_test.go, cli_http_test.go |
| 796 | `src/Mcp.test.ts:137` | Mcp | notifications are ignored (no response) | mcp_test.go, cli_http_test.go |
| 797 | `src/Mcp.test.ts:148` | Mcp | tools/call executes simple command | mcp_test.go, cli_http_test.go |
| 798 | `src/Mcp.test.ts:156` | Mcp | tools/call with args and options | mcp_test.go, cli_http_test.go |
| 799 | `src/Mcp.test.ts:168` | Mcp | tools/call with nested group command | mcp_test.go, cli_http_test.go |
| 800 | `src/Mcp.test.ts:180` | Mcp | tools/call unknown tool returns error | mcp_test.go, cli_http_test.go |
| 801 | `src/Mcp.test.ts:190` | Mcp | tools/call with sentinel error result | mcp_test.go, cli_http_test.go |
| 802 | `src/Mcp.test.ts:199` | Mcp | unknown method returns JSON-RPC error | mcp_test.go, cli_http_test.go |
| 803 | `src/Mcp.test.ts:208` | Mcp | ping returns empty object | mcp_test.go, cli_http_test.go |
| 804 | `src/Mcp.test.ts:216` | Mcp | options get defaults applied | mcp_test.go, cli_http_test.go |
| 805 | `src/Mcp.test.ts:225` | Mcp | streaming command buffers chunks into array | mcp_test.go, cli_http_test.go |
| 806 | `src/Mcp.test.ts:235` | Mcp | middleware runs for tool calls | mcp_test.go, cli_http_test.go |
| 807 | `src/Mcp.test.ts:275` | Mcp | middleware error blocks tool call | mcp_test.go, cli_http_test.go |
| 808 | `src/Mcp.test.ts:314` | Mcp | group middleware runs for nested tool calls | mcp_test.go, cli_http_test.go |
| 809 | `src/Mcp.test.ts:362` | Mcp | env schema is parsed for tool calls | mcp_test.go, cli_http_test.go |
| 810 | `src/Mcp.test.ts:378` | Mcp | streaming command sends progress notifications | mcp_test.go, cli_http_test.go |
| 811 | `src/Filter.test.ts:4` | parse | single key | filter_test.go, cli_output_test.go |
| 812 | `src/Filter.test.ts:16` | parse | dot notation | filter_test.go, cli_output_test.go |
| 813 | `src/Filter.test.ts:31` | parse | slice notation | filter_test.go, cli_output_test.go |
| 814 | `src/Filter.test.ts:47` | parse | mixed keys and slices | filter_test.go, cli_output_test.go |
| 815 | `src/Filter.test.ts:69` | parse | multiple paths | filter_test.go, cli_output_test.go |
| 816 | `src/Filter.test.ts:86` | parse | slice followed by dot path | filter_test.go, cli_output_test.go |
| 817 | `src/Filter.test.ts:105` | parse | comma inside slice is not a separator | filter_test.go, cli_output_test.go |
| 818 | `src/Filter.test.ts:133` | apply | selects single top-level key | filter_test.go, cli_output_test.go |
| 819 | `src/Filter.test.ts:138` | apply | selects nested key with dot notation | filter_test.go, cli_output_test.go |
| 820 | `src/Filter.test.ts:149` | apply | slices array | filter_test.go, cli_output_test.go |
| 821 | `src/Filter.test.ts:162` | apply | selects nested field after slice | filter_test.go, cli_output_test.go |
| 822 | `src/Filter.test.ts:184` | apply | multiple filter paths merged | filter_test.go, cli_output_test.go |
| 823 | `src/Filter.test.ts:194` | apply | returns scalar directly for single key selection | filter_test.go, cli_output_test.go |
| 824 | `src/Filter.test.ts:200` | apply | returns object for single key with object value | filter_test.go, cli_output_test.go |
| 825 | `src/Filter.test.ts:211` | apply | returns undefined for missing key | filter_test.go, cli_output_test.go |
| 826 | `src/Filter.test.ts:216` | apply | applies filter to each element when data is array | filter_test.go, cli_output_test.go |
| 827 | `src/Filter.test.ts:229` | apply | empty paths returns data unchanged | filter_test.go, cli_output_test.go |
| 828 | `src/internal/helpers.test.ts:6` | levenshtein | identical strings | internal/helpers_test.go |
| 829 | `src/internal/helpers.test.ts:10` | levenshtein | single insertion | internal/helpers_test.go |
| 830 | `src/internal/helpers.test.ts:14` | levenshtein | single deletion | internal/helpers_test.go |
| 831 | `src/internal/helpers.test.ts:18` | levenshtein | single substitution | internal/helpers_test.go |
| 832 | `src/internal/helpers.test.ts:22` | levenshtein | transposition counts as 2 | internal/helpers_test.go |
| 833 | `src/internal/helpers.test.ts:26` | levenshtein | empty strings | internal/helpers_test.go |
| 834 | `src/internal/helpers.test.ts:36` | suggest | returns closest match within threshold | internal/helpers_test.go |
| 835 | `src/internal/helpers.test.ts:40` | suggest | returns match for transposition | internal/helpers_test.go |
| 836 | `src/internal/helpers.test.ts:44` | suggest | returns undefined when no match is close enough | internal/helpers_test.go |
| 837 | `src/internal/helpers.test.ts:48` | suggest | returns undefined for empty candidates | internal/helpers_test.go |
| 838 | `src/internal/helpers.test.ts:52` | suggest | picks the closest among multiple candidates | internal/helpers_test.go |
| 839 | `src/internal/helpers.test.ts:56` | suggest | matches unambiguous prefix | internal/helpers_test.go |
| 840 | `src/internal/helpers.test.ts:60` | suggest | prefers shorter prefix match among ambiguous prefixes | internal/helpers_test.go |
| 841 | `src/internal/helpers.test.ts:64` | suggest | prefix match beats fuzzy match | internal/helpers_test.go |
| 842 | `src/internal/helpers.test.ts:68` | suggest | contains match beats fuzzy match | internal/helpers_test.go |
| 843 | `src/internal/helpers.test.ts:72` | suggest | case-insensitive matching | internal/helpers_test.go |
| 844 | `src/Schema.test.ts:4` | toJsonSchema | converts z.string() | schema_test.go, schema_cli_test.go |
| 845 | `src/Schema.test.ts:8` | toJsonSchema | converts z.number() | schema_test.go, schema_cli_test.go |
| 846 | `src/Schema.test.ts:12` | toJsonSchema | converts z.boolean() | schema_test.go, schema_cli_test.go |
| 847 | `src/Schema.test.ts:16` | toJsonSchema | converts z.enum() | schema_test.go, schema_cli_test.go |
| 848 | `src/Schema.test.ts:23` | toJsonSchema | converts z.array() | schema_test.go, schema_cli_test.go |
| 849 | `src/Schema.test.ts:30` | toJsonSchema | converts z.object() with required fields | schema_test.go, schema_cli_test.go |
| 850 | `src/Schema.test.ts:42` | toJsonSchema | .optional() removes from required | schema_test.go, schema_cli_test.go |
| 851 | `src/Schema.test.ts:61` | toJsonSchema | .default() adds default to schema | schema_test.go, schema_cli_test.go |
| 852 | `src/Schema.test.ts:74` | toJsonSchema | .describe() adds description | schema_test.go, schema_cli_test.go |
| 853 | `src/Schema.test.ts:87` | toJsonSchema | .meta({ deprecated: true }) adds deprecated to JSON Schema | schema_test.go, schema_cli_test.go |
| 854 | `src/Schema.test.ts:100` | toJsonSchema | converts z.bigint() as string | schema_test.go, schema_cli_test.go |
| 855 | `src/Schema.test.ts:104` | toJsonSchema | converts z.coerce.bigint() as string | schema_test.go, schema_cli_test.go |
| 856 | `src/Schema.test.ts:108` | toJsonSchema | converts z.object() with bigint field | schema_test.go, schema_cli_test.go |
| 857 | `src/Schema.test.ts:121` | toJsonSchema | converts z.date() as string | schema_test.go, schema_cli_test.go |
| 858 | `src/Schema.test.ts:125` | toJsonSchema | converts z.coerce.date() as string | schema_test.go, schema_cli_test.go |
| 859 | `src/Schema.test.ts:129` | toJsonSchema | full object with optional, default, and describe | schema_test.go, schema_cli_test.go |
| 860 | `src/Typegen.test.ts:4` | fromCli | simple commands with args and options | typegen_test.go |
| 861 | `src/Typegen.test.ts:28` | fromCli | command with no args or options | typegen_test.go |
| 862 | `src/Typegen.test.ts:43` | fromCli | sub-commands use full path | typegen_test.go |
| 863 | `src/Typegen.test.ts:69` | fromCli | deeply nested sub-commands | typegen_test.go |
| 864 | `src/Typegen.test.ts:91` | fromCli | enum types fromCli union of literals | typegen_test.go |
| 865 | `src/Typegen.test.ts:101` | fromCli | boolean types | typegen_test.go |
| 866 | `src/Typegen.test.ts:111` | fromCli | array types | typegen_test.go |
| 867 | `src/Typegen.test.ts:121` | fromCli | commands are sorted alphabetically | typegen_test.go |
| 868 | `src/Typegen.test.ts:132` | fromCli | const schema via z.literal | typegen_test.go |
| 869 | `src/Typegen.test.ts:142` | fromCli | array of union items gets parens | typegen_test.go |
| 870 | `src/Typegen.test.ts:152` | fromCli | null type | typegen_test.go |
| 871 | `src/Typegen.test.ts:162` | fromCli | nested object with properties | typegen_test.go |
| 872 | `src/Typegen.test.ts:172` | fromCli | optional properties use optional modifier | typegen_test.go |
| 873 | `src/Typegen.test.ts:187` | fromCli | mixed top-level and grouped commands | typegen_test.go |
| 874 | `src/SyncSkills.test.ts:17` |  | generates skill files and installs to canonical location | skill_sync_test.go, cli_skills_staleness_test.go |
| 875 | `src/SyncSkills.test.ts:48` |  | uses custom depth | skill_sync_test.go, cli_skills_staleness_test.go |
| 876 | `src/SyncSkills.test.ts:72` |  | sync results are sorted alphabetically | skill_sync_test.go, cli_skills_staleness_test.go |
| 877 | `src/SyncSkills.test.ts:107` |  | writes hash after successful sync | skill_sync_test.go, cli_skills_staleness_test.go |
| 878 | `src/SyncSkills.test.ts:130` |  | readHash returns undefined when no hash exists | skill_sync_test.go, cli_skills_staleness_test.go |
| 879 | `src/SyncSkills.test.ts:140` |  | installed SKILL.md contains frontmatter | skill_sync_test.go, cli_skills_staleness_test.go |
| 880 | `src/SyncSkills.test.ts:164` |  | sync returns unquoted descriptions from YAML frontmatter | skill_sync_test.go, cli_skills_staleness_test.go |
| 881 | `src/SyncSkills.test.ts:195` |  | list returns skills from command map | skill_sync_test.go, cli_skills_staleness_test.go |
| 882 | `src/SyncSkills.test.ts:213` |  | list shows installed status after sync | skill_sync_test.go, cli_skills_staleness_test.go |
| 883 | `src/SyncSkills.test.ts:239` |  | list shows not installed when synced skills are removed | skill_sync_test.go, cli_skills_staleness_test.go |
| 884 | `src/SyncSkills.test.ts:265` |  | list returns empty for CLI with no commands | skill_sync_test.go, cli_skills_staleness_test.go |
| 885 | `src/SyncSkills.test.ts:272` |  | list includes root command skill | skill_sync_test.go, cli_skills_staleness_test.go |
| 886 | `src/SyncSkills.test.ts:291` |  | list results are sorted alphabetically | skill_sync_test.go, cli_skills_staleness_test.go |
| 887 | `src/SyncMcp.test.ts:44` |  | returns bare name when argv[1] is undefined | syncmcp_test.go, cli_builtins_test.go |
| 888 | `src/SyncMcp.test.ts:49` |  | returns bare name when no node_modules in path | syncmcp_test.go, cli_builtins_test.go |
| 889 | `src/SyncMcp.test.ts:54` |  | returns bare name when package.json is missing | syncmcp_test.go, cli_builtins_test.go |
| 890 | `src/SyncMcp.test.ts:59` |  | returns bare name when dep is not found | syncmcp_test.go, cli_builtins_test.go |
| 891 | `src/SyncMcp.test.ts:64` |  | returns bare name when multiple deps exist | syncmcp_test.go, cli_builtins_test.go |
| 892 | `src/SyncMcp.test.ts:69` |  | returns URL specifier for https dep | syncmcp_test.go, cli_builtins_test.go |
| 893 | `src/SyncMcp.test.ts:74` |  | returns URL specifier for file: dep | syncmcp_test.go, cli_builtins_test.go |
| 894 | `src/SyncMcp.test.ts:79` |  | returns name@version for pinned version | syncmcp_test.go, cli_builtins_test.go |
| 895 | `src/SyncMcp.test.ts:84` |  | returns bare name for range specifier | syncmcp_test.go, cli_builtins_test.go |
| 896 | `src/SyncMcp.test.ts:89` |  | returns bare name for tag specifier | syncmcp_test.go, cli_builtins_test.go |
| 897 | `src/SyncMcp.test.ts:96` |  | register calls add-mcp and writes amp config | syncmcp_test.go, cli_builtins_test.go |
| 898 | `src/SyncMcp.test.ts:113` |  | register with agents: ["amp"] skips add-mcp | syncmcp_test.go, cli_builtins_test.go |
| 899 | `src/SyncMcp.test.ts:126` |  | register writes amp config to existing settings | syncmcp_test.go, cli_builtins_test.go |
| 900 | `src/Errors.test.ts:4` | BaseError | extends Error and sets name | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 901 | `src/Errors.test.ts:12` | BaseError | extracts details from cause | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 902 | `src/Errors.test.ts:23` | BaseError | walk() returns deepest cause | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 903 | `src/Errors.test.ts:30` | BaseError | walk(fn) returns first matching cause | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 904 | `src/Errors.test.ts:36` | BaseError | walk() without cause returns self | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 905 | `src/Errors.test.ts:43` | IncurError | has code, hint, retryable | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 906 | `src/Errors.test.ts:57` | IncurError | defaults retryable to false | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 907 | `src/Errors.test.ts:64` | ValidationError | has fieldErrors | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 908 | `src/Errors.test.ts:94` | ParseError | sets name | errors_test.go, cli_http_test.go, cli_exit_code_test.go |
| 909 | `src/Parser.test-d.ts:4` |  | narrows args from schema | parser_test.go, typegen_test.go (Go replacement for TS inference tests) |
| 910 | `src/Parser.test-d.ts:11` |  | narrows options from schema | parser_test.go, typegen_test.go (Go replacement for TS inference tests) |
| 911 | `src/Parser.test-d.ts:18` |  | defaults to empty objects when no schemas | parser_test.go, typegen_test.go (Go replacement for TS inference tests) |
| 912 | `src/Parser.test-d.ts:24` |  | z.output reflects .default() as non-optional | parser_test.go, typegen_test.go (Go replacement for TS inference tests) |
| 913 | `src/Parser.test-d.ts:31` |  | z.output reflects .optional() as optional | parser_test.go, typegen_test.go (Go replacement for TS inference tests) |
| 914 | `src/Parser.test-d.ts:38` |  | narrows both args and options together | parser_test.go, typegen_test.go (Go replacement for TS inference tests) |
| 915 | `src/Parser.test-d.ts:47` |  | defaults are typed from z.input of the options schema | parser_test.go, typegen_test.go (Go replacement for TS inference tests) |
| 916 | `src/Parser.test-d.ts:55` |  | defaults do not leak any | parser_test.go, typegen_test.go (Go replacement for TS inference tests) |
| 917 | `src/internal/utils.test.ts:18` |  | throws when default export is not a Cli | compile_test.go (Go external CLI compile/run replacement; runtime execution blocked on host) |
| 918 | `src/internal/utils.test.ts:24` |  | resolves entry from package.json bin (.ts) | compile_test.go (Go external CLI compile/run replacement; runtime execution blocked on host) |
| 919 | `src/internal/utils.test.ts:32` |  | resolves entry from package.json main | compile_test.go (Go external CLI compile/run replacement; runtime execution blocked on host) |
| 920 | `src/internal/utils.test.ts:39` |  | falls back to cli.ts when no package.json | compile_test.go (Go external CLI compile/run replacement; runtime execution blocked on host) |
| 921 | `src/internal/utils.test.ts:45` |  | resolves entry from string bin | compile_test.go (Go external CLI compile/run replacement; runtime execution blocked on host) |
| 922 | `src/internal/configSchema.test.ts:6` | fromCli | generates schema for root options and leaf commands | config_schema_test.go |
| 923 | `src/internal/configSchema.test.ts:70` | fromCli | generates schema for nested command groups | config_schema_test.go |
| 924 | `src/internal/configSchema.test.ts:138` | fromCli | returns schema with only $schema for cli with no commands | config_schema_test.go |
| 925 | `src/internal/configSchema.test.ts:148` | fromCli | skips fetch gateway commands | config_schema_test.go |
| 926 | `src/internal/configSchema.test.ts:164` | fromCli | includes commands without options as empty objects | config_schema_test.go |
| 927 | `src/internal/pm.test.ts:3` |  | detects pnpm from user agent | pm_test.go |
| 928 | `src/internal/pm.test.ts:10` |  | detects bun from user agent | pm_test.go |
| 929 | `src/internal/pm.test.ts:20` |  | detects pnpm from exec path | pm_test.go |
| 930 | `src/internal/pm.test.ts:30` |  | falls back to npx | pm_test.go |
| 931 | `src/bun-compile.test.ts:63` | bun build --compile | runs ping command | compile_test.go |
| 932 | `src/bun-compile.test.ts:68` | bun build --compile | runs command with args and options | compile_test.go |
| 933 | `src/bun-compile.test.ts:73` | bun build --compile | shows help | compile_test.go |
| 934 | `src/bun-compile.test.ts:80` | bun build --compile | shows version | compile_test.go |
| 935 | `src/Skillgen.test.ts:21` |  | generates skill file for single-command cli | skill_test.go, skill_sync_test.go (Go generator/sync replacement) |
| 936 | `src/Skillgen.test.ts:34` |  | generates split files for multi-command cli | skill_test.go, skill_sync_test.go (Go generator/sync replacement) |
| 937 | `src/Skillgen.test.ts:47` |  | collects group descriptions | skill_test.go, skill_sync_test.go (Go generator/sync replacement) |
| 938 | `src/Skillgen.test.ts:60` |  | includes args, options, and examples in output | skill_test.go, skill_sync_test.go (Go generator/sync replacement) |
| 939 | `src/middleware.test.ts:3` |  | returns the handler unchanged | middleware_test.go, cli_middleware_test.go |
