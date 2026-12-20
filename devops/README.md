# devops

Docker Compose files and Helm values for services run locally. Nothing here is
linked into the home directory; run each from its folder. See the
[architecture guide](../docs/architecture.md#folder-map).

| Path | Runs |
| --- | --- |
| `docker-compose-db.yaml`, `docker-compose-mongo.yaml`, `docker-compose-hashicorp.yaml` | Databases and HashiCorp services |
| `temporal/` | Temporal. See [temporal/README.md](temporal/README.md) |
| `traefik-proxy/` | Traefik. See [traefik-proxy/README.md](traefik-proxy/README.md) |
| `vault-config/`, `vault-production-in-local/` | Vault. See [vault-production-in-local/README.md](vault-production-in-local/README.md) |
| `authentik/`, `jaeger/`, `kong/`, `portainer/`, `twingate/`, `hotrod/` | Helm values per service |

The `devops` bootstrap task installs the command-line tools (Docker, kubectl,
Helm, Terraform); it does not start any service here.
