# Changelog

All notable changes are listed here. The project follows [Semantic Versioning](https://semver.org/); while it is at v0, a minor version may change the API.

## Unreleased

## 0.2.0 - 2026-12-29

### Changed

- **The project is renamed from earwig to gest**, after Jest and Pest. The module is now `github.com/kai0310/gest`, the package is `gest`, the command is `gest`, and the Laravel Go helpers are `github.com/kai0310/gest/laravel`. To move over, replace `github.com/kai0310/earwig` with `github.com/kai0310/gest` in your imports and `go.mod`. Nothing else in the API changed.
- Internal: the code is split into files by role, and formatted and checked with golangci-lint.

### Added

- A quick start for a new Laravel Go application, in `docs/laravel.md`.

## 0.1.0 - 2026-12-29

The first release. It was published under the old name, as `github.com/kai0310/earwig`; the names below are the current ones.

### Library

- `Suite`, `It`, `Test`, `Todo` and `Describe`.
- Hooks: `BeforeEach`, `AfterEach`, `BeforeAll`, `AfterAll`.
- Datasets with `With`, `Rows` and `Dataset`, and combinations of them.
- `Skip`, `SkipIf`, `Todo`, `Only`, `Parallel` and `Throws` on tests and groups.
- `Expect` with `Not`, `And` and `Each`, and these checks: `ToBe`, `ToEqual`, `ToBeIn`, `ToBeTrue`, `ToBeFalse`, `ToBeNil`, `ToBeZero`, `ToBeEmpty`, `ToHaveCount`, `ToHaveLength`, `ToContain`, `ToHaveKey`, `ToHaveKeys`, `ToHaveProperty`, `ToStartWith`, `ToEndWith`, `ToMatch`, `ToBeGreaterThan`, `ToBeGreaterThanOrEqual`, `ToBeLessThan`, `ToBeLessThanOrEqual`, `ToBeBetween`, `ToMatchError`, `ToThrow` and `ToSatisfy`.
- `This` for the running `*testing.T`, and `Let` for values that each test builds for itself.

### Runner

- `gest` prints the results of `go test` by package and test, with the output and the source of each failure.
- `--compact`, `--coverage`, `--min`, `-coverprofile`, `--no-color` and `--version`.

### Laravel Go

- `github.com/kai0310/gest/laravel`: `Uses`, `App`, `Using`, requests, `ActingAs`, models, database assertions, time and console commands, without passing a client around.
