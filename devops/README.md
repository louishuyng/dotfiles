# devops

Docker Compose files and Helm values for services run locally. Nothing here is
linked into the home directory; run each from its folder. See the
[architecture guide](../docs/architecture.md#folder-map).

| Path | Runs |
| --- | --- |
| `docker-compose-db.yaml`, `docker-compose-mongo.yaml` | Databases |
| `temporal/` | Temporal. See [temporal/README.md](temporal/README.md) |
| `traefik-proxy/` | Traefik. See [traefik-proxy/README.md](traefik-proxy/README.md) |
| `vault-production-in-local/` | Vault. See [vault-production-in-local/README.md](vault-production-in-local/README.md) |
| `authentik/`, `jaeger/`, `kong/`, `portainer/`, `twingate/`, `hotrod/` | Helm values per service |

The `devops` bootstrap task installs the command-line tools (Docker, kubectl,
Helm, Terraform); it does not start any service here.

## Install and upgrade a chart

`authentik/`, `jaeger/`, `portainer/` and `traefik-proxy/` are Helm charts. From the chart's
folder, one command installs it, or upgrades it when it is already there:

```bash
helm dep update .
helm upgrade --install --atomic --wait --create-namespace -n NAMESPACE -f values.yaml NAME .
```

| Chart (`NAME`) | `NAMESPACE` |
| --- | --- |
| `authentik` | `authentication` |
| `jaeger` | `observability` |
| `portainer` | `management` |
| `traefik` | `traefik` |

`twingate/`, `hotrod/` and `traefik-proxy/demo-apps/` are plain manifests: `kubectl apply -f FILE_OR_FOLDER`.

## Kong

From `kong/`, the control and data planes share a certificate:

```bash
helm repo add kong https://charts.konghq.com
kubectl create namespace kong
kubectl create secret generic kong-enterprise-license --from-literal=license="'{}'" -n kong
openssl req -new -x509 -nodes -newkey ec -pkeyopt ec_paramgen_curve:secp384r1 \
  -keyout tls.key -out tls.crt -days 1095 -subj /CN=kong_clustering
kubectl create secret tls kong-cluster-cert --cert=tls.crt --key=tls.key -n kong
rm tls.crt tls.key
helm install kong-cp kong/kong -n kong --values values-cp.yaml
helm install kong-dp kong/kong -n kong --values values-dp.yaml
kubectl port-forward -n kong service/kong-cp-kong-admin 8001
```

## Portainer agent for plain Docker

```bash
docker run -d -p 9001:9001 --name portainer_agent --restart=always \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v /var/lib/docker/volumes:/var/lib/docker/volumes portainer/agent:2.19.5
```
