# tools

Configs for command-line tools that are not a shell, a terminal, or an editor.
Placement rules and link targets are in the
[architecture guide](../docs/architecture.md#folder-map).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `git/` | `.gitconfig`, the global ignore file, and one identity file per work context in `gitconfig/` | `git` |
| `gh-dash/` | GitHub dashboard config | `git` |
| `yazi/` | File manager | `yazi` |
| `k9s/` | Kubernetes terminal UI and skins | `devops` |
| `superfile/` | File manager | `extras` |
| `irb/` | `.irbrc` | `runtimes` |
| `docker-compose/` | Service-name-to-path map read by the `docker-compose-up` shell function | none: read by path |
| `vimium/` | Vimium browser extension settings; import them in the extension's options page | none: manual import |

`git/.gitconfig` picks an identity with `includeIf` and absolute paths into
`git/gitconfig/`. After moving it, confirm with `git config --show-origin user.email`.
