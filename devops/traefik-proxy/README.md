# Traefik on a local cluster

From this folder:

```bash
kind create cluster --config=kind.config --image kindest/node:latest
kubectl create namespace development
kubectl apply -f metrics/
```

Install the chart as [devops/README.md](../README.md#install-and-upgrade-a-chart) describes, with
name and namespace `traefik`. Then add the demo app and open the dashboard at
`http://127.0.0.1:9000/dashboard/`:

```bash
kubectl apply -f demo-apps/
kubectl port-forward -n traefik deployment/traefik 9000:9000
kubectl logs -n traefik -f -l app.kubernetes.io/name=traefik -c tail-accesslogs
```
