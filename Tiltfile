# Tiltfile for Go JWT Authentication Microservice

# --- Configuration ---
APP_NAME = "auth-service"
DOCKER_IMAGE_REF = "your-docker-registry/" + APP_NAME # Replace with your actual registry or just use APP_NAME for local
DOCKERFILE_PATH = "deploy/Dockerfile"
MAIN_GO_PATH = "cmd/http/main.go"
APP_PORT = 8080 # Default port, should match what the app expects or be configurable
CONFIG_FILE_PATH = "config/env.json" # Path to the local config file

# --- Live Update / Reload Configuration ---
# Define what files trigger a rebuild/restart of the Go app
# This syncs changes into the running container and rebuilds/restarts the app
# Adjust paths based on your project structure
WATCHED_FILES = [
    "internal/**/*.go",
    "pkg/**/*.go",
    "cmd/**/*.go",
    "go.mod",
    "go.sum",
    CONFIG_FILE_PATH
]

# If you want to manage MongoDB with Tilt (optional)
# You can uncomment and adjust this section.
# Requires Docker to be running.
# K8S_RESOURCE_NAME_MONGO = "mongo-local"
# MONGO_PORT = 27017
# MONGO_IMAGE = "mongo:4.4"
# docker_compose_resource(
#    name=K8S_RESOURCE_NAME_MONGO,
#    manifest=docker_compose_yaml(services={
#        K8S_RESOURCE_NAME_MONGO: {
#            'image': MONGO_IMAGE,
#            'ports': ["%s:%s" % (MONGO_PORT, MONGO_PORT)],
#            # Add volumes for persistence if needed
#            # 'volumes': ['./mongo-data:/data/db']
#        }
#    })
# )
# print("MongoDB available at: mongodb://localhost:%s" % MONGO_PORT)


# --- Docker Image Build ---
# This defines how to build the Docker image for our application
# It uses the Dockerfile specified.
custom_build(
    DOCKER_IMAGE_REF,
    DOCKERFILE_PATH,
    skips_local_docker=True, # Important for live_update to work well with Go
    deps=WATCHED_FILES + [DOCKERFILE_PATH],
    live_update=[
        # Sync changed Go files into the container
        sync("internal/", "/app/internal/"),
        sync("pkg/", "/app/pkg/"),
        sync("cmd/", "/app/cmd/"),
        sync("go.mod", "/app/go.mod"),
        sync("go.sum", "/app/go.sum"),
        # Sync config file if it changes
        sync(CONFIG_FILE_PATH, "/app/" + CONFIG_FILE_PATH),

        # Rebuild and restart the Go application inside the container
        # The path to 'main.go' inside the container depends on your WORKDIR and COPY commands in Dockerfile
        # Assuming WORKDIR /app and source is copied there.
        # The output binary in the Dockerfile is /auth-service.
        # For live update, we often recompile inside the container or restart the pre-built binary.
        # Since our Dockerfile produces /auth-service, we restart it.
        # If we were compiling inside, it would be: run('go build -o /app/auth-service ./cmd/http/main.go', trigger=WATCHED_FILES),
        # For restarting a pre-built binary in a minimal image (like scratch), this live_update step
        # might need to be part of a development Docker image that has `go` tools.
        # However, with `custom_build` and `skips_local_docker=True`, Tilt focuses on local execution for Go.

        # For Go with Tilt, often better to run locally and let Tilt manage the process directly
        # rather than live_update into a scratch container.
        # Let's simplify for local Go binary execution first.
    ]
)


# --- Local Resource: Running the Go App Directly ---
# This runs the Go app locally using `go run` for fast iteration.
# Tilt will watch files and restart it on changes.
local_resource(
    APP_NAME + "-local",
    cmd="go run " + MAIN_GO_PATH,
    deps=WATCHED_FILES,
    # If you have a local env.json and want to ensure it's present or pass env vars
    # env={'APP_CONFIG_PATH': CONFIG_FILE_PATH} # Example if app reads config path from env
)

# --- Kubernetes Resource (Example, if you want to deploy to k8s via Tilt) ---
# This section is for deploying to a Kubernetes cluster.
# You'll need Helm charts or Kubernetes YAML files.
# k8s_yaml(['your-k8s-manifests/deployment.yaml', 'your-k8s-manifests/service.yaml'])
# k8s_resource(APP_NAME, port_forwards=("%d:%d" % (APP_PORT, APP_PORT)), extra_pod_selectors=[{'app': APP_NAME}])

# For Helm:
# helm_resource(
#    name=APP_NAME + '-helm',
#    chart='./charts/' + APP_NAME, # Path to your Helm chart
#    release_name=APP_NAME,
#    # values=['./charts/' + APP_NAME + '/values.yaml'], # Optional: specify values files
#    # set_vars={'image.repository': DOCKER_IMAGE_REF, 'image.tag': 'latest'}, # Override values
#    deps=['./charts/' + APP_NAME],
#    port_forwards=["%d:%d" % (APP_PORT, APP_PORT)],
#    resource_deps=[DOCKER_IMAGE_REF] # Depends on the image build
# )


# --- UI Configuration ---
# Add a button to the Tilt UI to open the app in the browser
# uibutton(
#    name="Open App",
#    text="Open App",
#    url="http://localhost:%d" % APP_PORT # Adjust if your app has a base path
# )

print("Tiltfile configured for %s" % APP_NAME)
print("Run 'tilt up' to start.")
print("Local Go app will run and restart on changes.")
print("Docker image '%s' can be built but is not automatically deployed by this basic Tiltfile." % DOCKER_IMAGE_REF)
print("Uncomment Kubernetes/Helm sections to enable deployment features.")

# Note on `custom_build` with `live_update` for Go into `scratch`:
# Live updating a Go binary into a `scratch` container is tricky because `scratch` has no shell or tools.
# The `custom_build` with `skips_local_docker=True` and `live_update` is more geared towards
# development containers that have `go` installed for recompilation, or for languages where
# file syncing is enough.
# For a compiled Go binary from a `scratch` image, a full `custom_build` (image rebuild)
# is often triggered by Tilt on file changes if `live_update` can't effectively restart the process.
# The `local_resource` approach is generally faster for Go local development iteration.
# The `custom_build` is still useful for producing the final Docker image.
# We can have both: `local_resource` for dev, and `docker_build` (a simpler form of custom_build) for the image.

# Let's refine:
# 1. Local Go execution with live reload.
# 2. Docker image build (without trying to live_update into scratch).

# Clear previous custom_build for refinement
update_settings(DISABLE_LEGACY_LIVE_UPDATE_FOR_GO=True) # Recommended for Go projects

# 1. Local Go execution for development
local_resource(
    APP_NAME + "-dev",
    cmd="go run " + MAIN_GO_PATH,
    deps=WATCHED_FILES,
    # You might need to pass environment variables for config here if your app expects them
    # e.g., env={'MONGO_URI': 'mongodb://localhost:27017', 'JWT_SECRET': 'local-secret'}
    # Or ensure your config/env.json is correctly set up for local dev.
)

# 2. Docker image build task (manual trigger or as dependency for k8s/helm)
docker_build(
    DOCKER_IMAGE_REF,
    DOCKERFILE_PATH,
    build_args={'BUILDKIT_INLINE_CACHE': '1'}, # Optional: for buildkit cache
    deps=WATCHED_FILES + [DOCKERFILE_PATH]
    # No live_update for scratch image, Tilt will rebuild the image on changes to deps.
)

# Example UI button for the locally run service
# Assuming the app serves on APP_PORT and config points to it.
# The default env.json has port 8080.
uibutton(
    name="Open Local App",
    text="Open App (Local)",
    url="http://localhost:%d/api/v1/docs/" % APP_PORT # Point to Swagger docs
)

# Add a resource to show MongoDB connection string (if you manage it outside Tilt)
# k8s_resource(
#    "local-mongodb-info",
#    command=["echo", "MongoDB for local dev: mongodb://localhost:27017"],
#    labels={"component": "database-info"}
# )

print("---")
print("Tilt configured for local development of '%s'." % APP_NAME)
print("Run 'tilt up'.")
print("The application will run locally using 'go run' and will restart on file changes.")
print("A Docker image can be built using 'docker_build(\"%s\")' via Tilt UI or as a dependency." % DOCKER_IMAGE_REF)
print("Ensure your local 'config/env.json' is configured correctly for local development (e.g., MongoDB URI).")
print("---")

# To make this more complete for local dev if MongoDB isn't running:
# You would typically use docker_compose or k8s_resource (if using kind/minikube) for MongoDB.
# Example with docker_compose for mongo:
# load('ext://docker_compose', 'docker_compose')
# docker_compose('docker-compose.dev.yml') # Assuming you have a docker-compose for mongo

# For this exercise, we'll assume MongoDB is handled by the user for local dev,
# or they can uncomment the docker_compose_resource section above.

# Make sure the default port in config/env.json is what you expect for local testing.
# The `local_resource` will use that configuration.
