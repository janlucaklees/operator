# Language → release-please release-type map

Used to pick `release-type` for the primary language, and the `extra-files`
recipe for every other detected language whose version should stay in sync.

| Language / ecosystem      | Detected via                                | `release-type` (if primary)                              | Native version file                                                       | `extra-files` recipe (if secondary)                                                                                                                       |
| ------------------------- | ------------------------------------------- | -------------------------------------------------------- | ------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Node / TypeScript         | `package.json`                              | `node`                                                   | `package.json` (`.version`)                                               | `{"type": "json", "path": "<path>/package.json", "jsonpath": "$.version"}`                                                                                |
| Python                    | `pyproject.toml` / `setup.py` / `setup.cfg` | `python`                                                 | `pyproject.toml` (`[tool.poetry].version` or PEP 621 `[project].version`) | `{"type": "toml", "path": "<path>/pyproject.toml", "jsonpath": "$.tool.poetry.version"}` (swap to `$.project.version` for PEP 621 projects)               |
| Rust                      | `Cargo.toml`                                | `rust`                                                   | `Cargo.toml` (`[package].version`)                                        | `{"type": "toml", "path": "<path>/Cargo.toml", "jsonpath": "$.package.version"}`                                                                          |
| Java (Maven)              | `pom.xml`                                   | `java`                                                   | `pom.xml`                                                                 | `{"type": "xml", "path": "<path>/pom.xml", "xpath": "/project/version"}`                                                                                  |
| PHP                       | `composer.json`                             | `php`                                                    | `composer.json`                                                           | `{"type": "json", "path": "<path>/composer.json", "jsonpath": "$.version"}`                                                                               |
| Go                        | `go.mod`                                    | `go`                                                     | none — Go modules version by VCS tag only, nothing in-repo to rewrite     | not applicable                                                                                                                                            |
| Ruby                      | `*.gemspec` / `Gemfile`                     | `ruby`                                                   | version constant location varies per gem layout                           | `{"type": "generic", "path": "<path to file defining VERSION>"}` — confirm the exact file/pattern with the user, gemspecs aren't uniform enough to assume |
| .NET / C#                 | `*.csproj`                                  | not natively supported → use `simple` for the whole repo | none native                                                               | `{"type": "xml", "path": "<path>/X.csproj", "xpath": "//Version"}`                                                                                        |
| Gradle (Java/Kotlin)      | `build.gradle` / `build.gradle.kts`         | not natively supported → use `simple`                    | none native                                                               | version usually a top-level `version = "..."` line — `type: "generic"`, confirm exact match with the user                                                 |
| Anything else / ambiguous | —                                           | `simple`                                                 | none                                                                      | ask the user for the exact file + field before adding as an extra-file; don't guess                                                                       |

## Picking `release-type` when nothing fits well

`simple` is the safe universal fallback: it only maintains the manifest file
and `CHANGELOG.md`, no source-file rewriting. Prefer it over guessing at an
unsupported release-type.

## Multiple ecosystems present

Single unified version (this skill's only mode): one `packages["."]` entry
using the _primary_ language's `release-type`, every other detected
ecosystem's manifest wired in as `extra-files` so all versions move together.
Never create multiple `packages` entries — that produces independent
versioning per package, which is out of scope here.
