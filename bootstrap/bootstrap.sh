#! /bin/bash
# Builds the setup program and runs it. A machine without Go gets a private copy in the cache folder.
set -e

here=$(cd -P -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
version=1.27.5
cache=${XDG_CACHE_HOME:-"$HOME/.cache"}/dotfiles-bootstrap
fail() { printf '  [FAIL] %s\n' "$*" >&2; exit 1; }

if ! command -v go >/dev/null; then
  case "$(uname -s)-$(uname -m)" in
    Darwin-arm64) build=darwin-arm64 sum=fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0 ;;
    Darwin-x86_64) build=darwin-amd64 sum=830cfc7aa9cac957f03908131bee2a0e0e5d5b22f1596e2b5dcdd8740e1ee597 ;;
    Linux-aarch64) build=linux-arm64 sum=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb ;;
    Linux-x86_64) build=linux-amd64 sum=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91 ;;
    *) fail "Unsupported system: $(uname -s) $(uname -m)." ;;
  esac
  private="$cache/go-$version"
  if [[ ! -x "$private/go/bin/go" ]]; then
    printf '  [INFO] Downloading Go %s to %s\n' "$version" "$private"
    mkdir -p "$private"
    curl -fsSL "https://go.dev/dl/go$version.$build.tar.gz" -o "$private/go.tar.gz"
    if command -v sha256sum >/dev/null; then found=$(sha256sum "$private/go.tar.gz")
    else found=$(shasum -a 256 "$private/go.tar.gz"); fi
    [[ "${found%% *}" == "$sum" ]] || fail 'The Go download does not match its checksum.'
    mkdir -p "$private/new"
    tar -xzf "$private/go.tar.gz" -C "$private/new"
    mv "$private/new/go" "$private/go"
    rm -rf "$private/go.tar.gz" "$private/new"
  fi
  export PATH="$PATH:$private/go/bin" GOPATH="$private/path" GOCACHE="$private/build"
fi

GOTOOLCHAIN=auto go -C "$here" build -o "$cache/bootstrap" .
cd "$here"
exec "$cache/bootstrap" "$@"
