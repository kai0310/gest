# Releasing

The repository holds two modules, and they are tagged separately:

| Module | Directory | Tag |
|---|---|---|
| `github.com/kai0310/earwig` | `/` | `v0.1.0` |
| `github.com/kai0310/earwig/laravel` | `/laravel` | `laravel/v0.1.0` |

`laravel` depends on the root module. During development, `laravel/go.mod` points at the directory above it with a `replace` line. Go ignores `replace` lines of a dependency, so **a tag of `laravel` must not carry it**: it has to require a version of the root module that exists.

## Steps

1. Make sure CI is green on `main`.
2. Move the notes under "Unreleased" in `CHANGELOG.md` to a heading for the new version, and commit.
3. Tag the root module and push the tag:

   ```sh
   git tag -m "v0.1.0" v0.1.0
   git push origin v0.1.0
   ```

4. Point `laravel` at that version, without the `replace` line:

   ```sh
   cd laravel
   go mod edit -dropreplace=github.com/kai0310/earwig -require=github.com/kai0310/earwig@v0.1.0
   go mod tidy
   go test ./...
   git commit -am "chore: require earwig v0.1.0 in the laravel module"
   git tag -m "laravel/v0.1.0" laravel/v0.1.0
   git push origin main laravel/v0.1.0
   ```

5. Put the `replace` line back for development, and commit:

   ```sh
   go mod edit -replace=github.com/kai0310/earwig=..
   go mod tidy
   git commit -am "chore: develop the laravel module against the working tree"
   git push origin main
   ```

6. Check that both modules can be installed from a directory outside the repository:

   ```sh
   go install github.com/kai0310/earwig/cmd/earwig@v0.1.0
   go get github.com/kai0310/earwig/laravel@v0.1.0
   ```

A tag cannot be changed once the Go module proxy has seen it. If something is wrong, release the next patch version.

## Before the first release

- Decide the module path. It cannot be renamed after the first tag without breaking every import.
- `go install …@latest` and `go get` in the README work only once the repository is public and tagged.
