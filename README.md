# Simple Go API for Magic Containers

A minimal Go HTTP server that returns `Hello world from Magic Containers` - ready to deploy on [Bunny Magic Containers](https://bunny.net/magic-containers/).

## What's included

- `main.go` - HTTP server listening on port `8080`
- `Dockerfile` - Multi-stage build producing a tiny Alpine-based image
- `docker-compose.yml` - Local development setup with Redis
- `.github/workflows/deploy.yml` - GitHub Actions workflow to build, push to GitHub Container Registry, and deploy to Magic Containers

## Run locally

```bash
go run main.go
```

```bash
curl http://localhost:8080/
# Hello world from Magic Containers
```

## Deploy to Magic Containers

### 1. Fork and push

Fork this repository and push to the `main` branch. The GitHub Actions workflow will automatically build the Docker image and push it to `ghcr.io/<your-username>/mc-template-go-api` tagged with both `latest` and the commit SHA.

### 2. Make the package public

Go to your GitHub profile → **Packages** → select the `mc-template-go-api` package → **Package settings** → change visibility to **Public**.

### 3. Create an app on Magic Containers

1. Log in to the [bunny.net dashboard](https://dash.bunny.net) and navigate to **Magic Containers**.
2. Click **Create App**.
3. Add a container with the following settings:
   - **Registry**: GitHub Container Registry (`ghcr.io`)
   - **Image**: `ghcr.io/<your-username>/mc-template-go-api:latest`
4. Add an **Endpoint** and set the port to `8080`.
5. Confirm and deploy.

### 4. Test it

Once deployed, you'll get a `*.bunny.run` URL:

```bash
curl https://mc-xxx.bunny.run/
# Hello world from Magic Containers
```

## Continuous deployment

The workflow automatically deploys to Magic Containers on every push to `main`. Configure the following in your repository settings:

- **Variable** `APP_ID` - your Magic Containers app ID
- **Secret** `BUNNYNET_API_KEY` - your bunny.net API key
