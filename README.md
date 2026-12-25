# l7lb

> [!WARNING]
> This is a proof of concept (POC). It is not ready for production.

A Go library that balances **every HTTP request** between the pods of a Kubernetes Service.

A normal Service (ClusterIP) balances **connections**. HTTP clients keep connections open and reuse them, so one pod can get most of the requests. `l7lb` is an `http.RoundTripper` that finds the pods itself and picks one for each request.

| 100 RPS, one connection | Pod 1 | Pod 2 | Pod 3 |
|---|---|---|---|
| ClusterIP Service | 0 | 0 | 100 |
| l7lb | ~33 | ~33 | ~33 |

The same k6 test at 50 RPS, in Grafana:

**Without l7lb**, one pod gets everything:

![Grafana without l7lb: one pod gets 50 requests per second, the other two get none](docs/grafana-rps-without-l7lb.png)

**With l7lb**, each pod gets about 17 RPS:

![Grafana: the RPS lines of the three pods lie on top of each other at about 17 requests per second](docs/grafana-rps-per-pod.png)

## How it works

```mermaid
flowchart LR
    app["Your app"] --> check{"Listed<br/>host?"}

    subgraph transport["l7lb transport"]
        check -- yes --> pick["Pick a pod"]
        updater["Updater"] --> list[("Pod list")]
        list --> pick
    end

    api["Kubernetes API"] --> updater
    pick --> pod1["Pod 1"]
    pick --> pod2["Pod 2"]
    pick --> pod3["Pod 3"]
    check -- no --> normal["Normal request"]
```

- **Updater:** reads the Service and its EndpointSlices from the Kubernetes API every `RefreshInterval`.
- **Pick a pod:** takes two random pods and uses the one that got fewer requests. The request goes straight to the pod's `IP:port`.
- **No pods found:** the request goes to the normal Service.
- The path, query and `Host` header stay the same. Only the address changes.
- Hosts that aren't listed are never touched.
- If the Kubernetes API fails, the last known pods are used.

## Usage

```go
config, err := rest.InClusterConfig()
// ...
clientSet, err := kubernetes.NewForConfig(config)
// ...
provider, err := endpoints.NewK8sEndpointsProvider(clientSet)
// ...

transport, err := l7lb.NewL7Transport(http.DefaultTransport, l7lb.L7TransportConfig{
	IncludedHosts:   []string{"http://echo-service.l7lb.svc.cluster.local"},
	Reader:          provider,
	RefreshInterval: 5 * time.Second,
})
if err != nil {
	log.Fatal(err)
}
defer transport.Cancel() // stops the updaters

client := &http.Client{Transport: transport}
```

Hosts must be full Service names: `http://<service>.<namespace>.svc.cluster.local[:port]`.

The app's ServiceAccount needs these permissions in the namespace of each Service:

| Resource | API group | Verb |
|---|---|---|
| `services` | core (`""`) | `get` |
| `endpointslices` | `discovery.k8s.io` | `list` |

Without them, requests still work but go through the normal Service, so they aren't balanced. See [l7lb-client.yaml](scripts/k8s/l7lb-client.yaml) for an example.

## Try it locally

You need Docker Desktop with Kubernetes turned on.

```sh
docker build -f cmd/echo-server/Dockerfile -t l7lb-echo:dev .
docker build -f cmd/echo/Dockerfile -t l7lb-client:dev .

kubectl apply -f scripts/k8s/namespace.yaml
kubectl apply -f scripts/k8s/echo-deployment.yaml -f scripts/k8s/l7lb-client.yaml -f scripts/k8s/monitoring.yaml

kubectl -n monitoring port-forward svc/grafana 3000:3000    # terminal 1, http://localhost:3000
kubectl -n l7lb port-forward svc/l7lb-client 8080:80        # terminal 2
k6 run scripts/k6/load-test.js                              # terminal 3, 50 RPS for 20 minutes
```

Grafana shows the RPS of each pod.

## Limits for now

- The Kubernetes provider is in `internal/`, so other modules can't import it yet.
- Plain HTTP only, no HTTPS.
- `ExternalName` Services aren't balanced.
- Pods that aren't ready can still get requests.
