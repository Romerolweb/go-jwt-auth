# Auth Service Helm Chart

This Helm chart deploys the Go JWT Authentication Microservice on Kubernetes.

## Prerequisites

- Kubernetes cluster (e.g., Minikube, Kind, GKE, EKS, AKS)
- Helm 3 installed

## Installing the Chart

1.  **Add Repository (If applicable):**
    If the chart is packaged and hosted in a Helm repository, add the repository first:
    ```sh
    helm repo add [your-repo-name] [your-repo-url]
    helm repo update
    ```

2.  **Install Chart:**
    To install the chart with the release name `my-auth-service`:

    ```sh
    # If installing from a local path:
    helm install my-auth-service ./charts/auth-service --values ./charts/auth-service/values.yaml

    # If installing from a repository:
    # helm install my-auth-service [your-repo-name]/auth-service --values your-custom-values.yaml
    ```

    **Important:** You **must** override default secrets in `values.yaml` or provide your own `values.yaml` file for production deployments. Specifically, `appSecrets.jwtSecret` and `appSecrets.databaseUrl` need to be set to secure, production-ready values.

    Example of overriding values during install:
    ```sh
    helm install my-auth-service ./charts/auth-service \
      --set appSecrets.jwtSecret="a-very-strong-and-long-random-jwt-secret" \
      --set appSecrets.databaseUrl="mongodb://produser:prodpassword@mongodb-prod.example.com:27017/authdb" \
      --set image.repository="youractualdockerhubuser/auth-service" \
      --set image.tag="latest"
    ```

## Uninstalling the Chart

To uninstall/delete the `my-auth-service` deployment:

```sh
helm uninstall my-auth-service
```

## Configuration

The following table lists the configurable parameters of the Auth Service chart and their default values.

| Parameter                       | Description                                                                                                | Default                                           |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| `replicaCount`                  | Number of replicas for the deployment.                                                                     | `1`                                               |
| `image.repository`              | Image repository for the auth service.                                                                     | `your-docker-registry/auth-service` (Update this!) |
| `image.pullPolicy`              | Image pull policy.                                                                                         | `IfNotPresent`                                    |
| `image.tag`                     | Image tag. Defaults to `Chart.AppVersion`.                                                                 | `""`                                              |
| `imagePullSecrets`              | Array of image pull secrets.                                                                               | `[]`                                              |
| `nameOverride`                  | String to override the default chart name.                                                                 | `""`                                              |
| `fullnameOverride`              | String to override the fully qualified application name.                                                     | `""`                                              |
| `serviceAccount.create`         | Specifies whether a service account should be created.                                                     | `true`                                            |
| `serviceAccount.annotations`    | Annotations to add to the service account.                                                                 | `{}`                                              |
| `serviceAccount.name`           | The name of the service account to use. If not set and create is true, a name is generated.                | `""`                                              |
| `podAnnotations`                | Annotations to add to the pods.                                                                            | `{}`                                              |
| `podSecurityContext`            | Pod security context settings.                                                                             | `{}`                                              |
| `securityContext`               | Container security context. `runAsNonRoot` and `runAsUser` are recommended.                                | `{ runAsNonRoot: true, runAsUser: 1001 }`        |
| `service.type`                  | Kubernetes service type.                                                                                   | `ClusterIP`                                       |
| `service.port`                  | Port the Kubernetes service listens on.                                                                    | `80`                                              |
| `service.targetPort`            | Port the application container exposes and listens on (from `env.json`).                                   | `8080`                                            |
| `ingress.enabled`               | Enables Ingress resource.                                                                                  | `false`                                           |
| `ingress.className`             | Ingress class name.                                                                                        | `""`                                              |
| `ingress.annotations`           | Annotations for Ingress.                                                                                   | `{}`                                              |
| `ingress.hosts`                 | Host configuration for Ingress.                                                                            | `[{ host: "auth-service.local", paths: [...] }]` |
| `ingress.tls`                   | TLS configuration for Ingress.                                                                             | `[]`                                              |
| `resources`                     | CPU/Memory resource requests and limits.                                                                   | `{}` (Recommended to set for production)        |
| `autoscaling.enabled`           | Enables Horizontal Pod Autoscaler.                                                                         | `false`                                           |
| `autoscaling.minReplicas`       | Minimum number of replicas for HPA.                                                                        | `1`                                               |
| `autoscaling.maxReplicas`       | Maximum number of replicas for HPA.                                                                        | `10`                                              |
| `autoscaling.targetCPU...`    | Target CPU utilization for HPA.                                                                            | `80`                                              |
| `appConfig.*`                   | Non-sensitive application configuration for `env.json` (see `values.yaml` for structure).                    | (various defaults)                                |
| `appSecrets.jwtSecret`          | **Required.** The JWT signing secret. **Must be overridden for production.**                               | `"your-super-secret-jwt-key-replace-me"`          |
| `appSecrets.databaseUrl`        | **Required.** The MongoDB connection URL. **Must be overridden for production.**                             | `"mongodb://user:password@host:port/dbname_replace_me"` |
| `secretName`                    | Name for the Kubernetes Secret object. Auto-generated if empty.                                            | `""`                                              |
| `configMapName`                 | Name for the Kubernetes ConfigMap object. Auto-generated if empty.                                         | `""`                                              |
| `useExistingSecret`             | If true, the chart will not create a new Secret but use `existingSecretName`.                              | `false`                                           |
| `existingSecretName`            | Name of an existing Kubernetes Secret to use if `useExistingSecret` is true.                               | `""`                                              |

### Application Configuration via Environment Variables

The Helm chart sets the following environment variables in the deployment, sourced from the Kubernetes Secret:
-   `JWT_SECRET`: The JWT signing secret.
-   `DATABASE_URL`: The MongoDB connection string.

The Go application **must be configured to read these environment variables** and use them to override or populate the corresponding values usually read from `config/env.json`. If the application does not support this, the `config/env.json` file itself would need to be templated more directly with secret values (less ideal) or an init container/entrypoint script used to substitute these values into the `config/env.json` file before the application starts. The current chart assumes the application will use these environment variables.
