# Changelog

All notable changes are listed here. The project follows [Semantic Versioning](https://semver.org/); while it is at v0, a minor version may change the API.

## Unreleased

## 0.1.0 - 2026-12-29

The first release.

### Library

- `Suite`, `It`, `Test`, `Todo` and `Describe`.
- Hooks: `BeforeEach`, `AfterEach`, `BeforeAll`, `AfterAll`.
- Datasets with `With`, `Rows` and `Dataset`, and combinations of them.
- `Skip`, `SkipIf`, `Todo`, `Only`, `Parallel` and `Throws` on tests and groups.
- `Expect` with `Not`, `And` and `Each`, and these checks: `ToBe`, `ToEqual`, `ToBeIn`, `ToBeTrue`, `ToBeFalse`, `ToBeNil`, `ToBeZero`, `ToBeEmpty`, `ToHaveCount`, `ToHaveLength`, `ToContain`, `ToHaveKey`, `ToHaveKeys`, `ToHaveProperty`, `ToStartWith`, `ToEndWith`, `ToMatch`, `ToBeGreaterThan`, `ToBeGreaterThanOrEqual`, `ToBeLessThan`, `ToBeLessThanOrEqual`, `ToBeBetween`, `ToMatchError`, `ToThrow` and `ToSatisfy`.
- `This` for the running `*testing.T`, and `Let` for values that each test builds for itself.

### Runner

- `earwig` prints the results of `go test` by package and test, with the output and the source of each failure.
- `--compact`, `--coverage`, `--min`, `-coverprofile`, `--no-color` and `--version`.

### Laravel Go

- `github.com/kai0310/earwig/laravel`: `Uses`, `App`, `Using`, requests, `ActingAs`, models, database assertions, time and console commands, without passing a client around.
