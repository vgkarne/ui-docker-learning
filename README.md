# React + Vite

This template provides a minimal setup to get React working in Vite with HMR and some ESLint rules.

Currently, two official plugins are available:

- [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react) uses [Oxc](https://oxc.rs)
- [@vitejs/plugin-react-swc](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react-swc) uses [SWC](https://swc.rs/)

## React Compiler

The React Compiler is not enabled on this template because of its impact on dev & build performances. To add it, see [this documentation](https://react.dev/learn/react-compiler/installation).

## Docker

This project includes Docker configuration for both development and production environments.

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) installed and running
- [Docker Compose](https://docs.docker.com/compose/) installed

### Development Environment

The development setup runs the application with hot module replacement (HMR) for a better development experience.

**Start the development server:**

```bash
docker compose -f docker-compose.dev.yml up --build
```

**Service Details:**

- Application runs on `http://localhost:3000`
- Port mapping: `3000:5173` (host:container)
- Environment file: `.env.development`
- Auto-reload enabled with HMR support

**Stop the development server:**

```bash
docker compose -f docker-compose.dev.yml down
```

**Run in the background:**

```bash
docker compose -f docker-compose.dev.yml up -d --build
```

### Production Environment

The production setup runs the application with production mode configuration.

**Start the production server:**

```bash
docker compose -f docker-compose.prod.yml up --build
```

**Service Details:**

- Application runs on `http://localhost:3001`
- Port mapping: `3001:5173` (host:container)
- Environment file: `.env.production`
- Production mode optimizations enabled

**Stop the production server:**

```bash
docker compose -f docker-compose.prod.yml down
```

**Run in the background:**

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

### Common Docker Commands

| Command                                                | Description                                    |
| ------------------------------------------------------ | ---------------------------------------------- |
| `docker compose -f docker-compose.dev.yml up --build`  | Build and start development environment        |
| `docker compose -f docker-compose.dev.yml down`        | Stop and remove development containers         |
| `docker compose -f docker-compose.dev.yml logs -f`     | View live logs from development container      |
| `docker compose -f docker-compose.prod.yml up --build` | Build and start production environment         |
| `docker compose -f docker-compose.prod.yml down`       | Stop and remove production containers          |
| `docker compose -f docker-compose.prod.yml logs -f`    | View live logs from production container       |
| `docker build -t hello-ui:latest .`                    | Build Docker image with custom tag             |
| `docker ps`                                            | List running containers                        |
| `docker images`                                        | List available Docker images                   |
| `docker system prune`                                  | Remove unused images, containers, and networks |

### Docker Image Details

- **Base Image:** `node:20-alpine`
- **Working Directory:** `/app`
- **Exposed Port:** `5173`
- **Includes:** Node.js, npm, and all project dependencies

### Troubleshooting

**Port already in use:**
If port 3000 or 3001 is already in use, you can either:

- Stop the conflicting service: `docker compose -f docker-compose.dev.yml down`
- Map to a different host port by editing the `docker-compose.yml` file

**Out of memory:**
Increase Docker's available memory in Docker Desktop settings.

**Build cache issues:**
Clear the build cache and rebuild:

```bash
docker system prune -a
docker compose -f docker-compose.dev.yml up --build
```

## Expanding the ESLint configuration

If you are developing a production application, we recommend using TypeScript with type-aware lint rules enabled. Check out the [TS template](https://github.com/vitejs/vite/tree/main/packages/create-vite/template-react-ts) for information on how to integrate TypeScript and [`typescript-eslint`](https://typescript-eslint.io) in your project.
