# Awesome Backend

[![Go Report Card](https://goreportcard.com/badge/github.com/LoveKhatri/aegis)](https://goreportcard.com/report/github.com/LoveKhatri/aegis)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A production-ready backend foundation built with Go, featuring a robust authentication system, multi-database support, and essential backend services. This project provides a solid starting point for building scalable and secure web applications.

## ✨ Features

- **Comprehensive Authentication System**:

  - OAuth 2.0 support for Google, GitHub, and Discord.
  - Secure session management with Redis.
  - CSRF protection on # Awesome Backend

  [![Maintenance](https://img.shields.io/badge/status-maintenance-orange.svg)](https://github.com/LoveKhatri/aegis)
  [![Contributions Welcome](https://img.shields.io/badge/contributions-welcome-brightgreen.svg)](https://github.com/LoveKhatri/aegis/issues)
  [![Go Report Card](https://goreportcard.com/badge/github.com/LoveKhatri/aegis)](https://goreportcard.com/report/github.com/LoveKhatri/aegis)
  [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

  A production-ready backend foundation built with Go, featuring a robust authentication system, multi-database support, and essential backend services. This project provides a solid starting point for building scalable and secure web applications.

  > **Project Status:** This project is not currently in active development, and there is no ETA for when development will resume. However, the existing codebase is stable and provides a solid foundation. I encourage open-source contributions! Please feel free to create issues for bugs or submit pull requests for fixes and improvements.

  ## ✨ Features

  - **Comprehensive Authentication System**:
    - OAuth 2.0 support for Google, GitHub, and Discord.
    - Secure session management with Redis.
    - CSRF protection on authenticated routes.
    - Role-based access control (RBAC) stubs.
  - **Multi-Database Ready**:
    - **PostgreSQL**: For structured, relational data (e.g., users, profiles).
    - **MongoDB**: For flexible, unstructured data.
    - **Redis**: For caching, session storage, and real-time messaging.
  - **Robust Backend Services**:
    - **Structured Logging**: Advanced logging with `zap` and `lumberjack`, with separate logs for different modules (app, auth, ratelimit, requests).
    - **Rate Limiting**: Middleware to protect against brute-force attacks and abuse.
    - **Metrics & Monitoring**: Integrated Prometheus for metrics and prepared for Grafana/Loki for visualization and log aggregation.
    - **Configuration Management**: Centralized and environment-based configuration using `viper`.
  - **Containerized & Easy to Deploy**:
    - Dockerized setup with `docker-compose` for all services.
    - `Makefile` with commands for building, testing, and running the application.

  ## 🛠️ Tech Stack

  - **Language**: [Go](https://golang.org/)
  - **Framework**: [Gin](https://gin-gonic.com/)
  - **Databases**: [PostgreSQL](https://www.postgresql.org/), [MongoDB](https://www.mongodb.com/), [Redis](https://redis.io/)
  - **Authentication**: [Goth](https://github.com/markbates/goth) for OAuth2
  - **Configuration**: [Viper](https://github.com/spf13/viper)
  - **Logging**: [Zap](https://github.com/uber-go/zap)
  - **Containerization**: [Docker](https://www.docker.com/) & [Docker Compose](https://docs.docker.com/compose/)
  - **Metrics**: [Prometheus](https://prometheus.io/)

  ## 🚀 Getting Started

  ### Prerequisites

  - [Go](https://golang.org/doc/install) (v1.23 or newer)
  - [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
  - [Infisical CLI](https://infisical.com/docs/cli/overview) (for secret management, as used in the Makefile) or willingness to manage environment variables manually.

  ### Installation

  1.  **Clone the repository:**

      ```sh
      git clone https://github.com/LoveKhatri/aegis.git
      cd aegis
      ```

  2.  **Set up environment variables:**
      This project uses Infisical for secret management. You can either set up an Infisical project or create a `.env` file in the root directory.

      Rename `.env.example` to `.env` and fill in the required values:

      ```sh
      mv .env.example .env
      ```

  3.  **Run the services:**
      The easiest way to get started is with Docker Compose, which will spin up the backend and all required databases.

      ```sh
      make docker
      ```

      This command uses `infisical run` to inject secrets. If you are using a `.env` file, you may need to adjust the `docker-compose.yml` or load the variables into your shell before running `docker compose up`.

  4.  **Run the application:**
      You can run the application in development mode using the Makefile:
      ```sh
      make dev
      ```
      This will start the server on `http://localhost:8080`.

  ## 📂 Project Structure

  ```
  .
  ├── cmd/                  # Application entrypoint
  ├── config/               # Configuration files (Viper)
  ├── internal/             # Private application logic
  │   ├── auth/             # Authentication services and logic
  │   ├── server/           # Gin server setup, middleware, and routes
  │   └── services/         # Connectors for external services (DBs, Kafka)
  ├── pkg/                  # Reusable packages (logger, metrics, ratelimit)
  ├── types/                # Shared data structures and types
  ├── docker-compose.yml    # Docker setup for all services
  ├── Dockerfile            # Dockerfile for the Go application
  └── Makefile              # Helper commands for development
  ```

  ## ↔️ API Endpoints

  The server exposes the following main endpoints:

  - `GET /health`: Health check.
  - `GET /auth/:provider`: Initiate OAuth2 flow (e.g., `/auth/google`).
  - `GET /auth/:provider/callback`: OAuth2 callback URL.
  - `POST /auth/logout`: Log out and clear the session.
  - `GET /api/profile`: Example protected route to get user profile.

  ## ⚙️ Configuration

  The application is configured through YAML files in the `/config` directory and environment variables. `Viper` loads configuration in the following order:

  1.  `config/base.yaml`
  2.  `config/{environment}.yaml` (e.g., `development.yaml`)
  3.  Environment variables

  See `config/base.yaml` for all available configuration options.

  ## 🤝 Contributing

  Contributions are welcome! Please feel free to submit a Pull Request.

  1.  Fork the repository.
  2.  Create your feature branch (`git checkout -b feature/AmazingFeature`).
  3.  Commit your changes (`git commit -m 'Add some AmazingFeature'`).
  4.  Push to the branch (`git push origin feature/AmazingFeature`).
  5.  Open a Pull Request.

  ## 📄 License

  This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
  authenticated routes.

  - Role-based access control (RBAC) stubs.

- **Multi-Database Ready**:
  - **PostgreSQL**: For structured, relational data (e.g., users, profiles).
  - **MongoDB**: For flexible, unstructured data.
  - **Redis**: For caching, session storage, and real-time messaging.
- **Robust Backend Services**:
  - **Structured Logging**: Advanced logging with `zap` and `lumberjack`, with separate logs for different modules (app, auth, ratelimit, requests).
  - **Rate Limiting**: Middleware to protect against brute-force attacks and abuse.
  - **Metrics & Monitoring**: Integrated Prometheus for metrics and prepared for Grafana/Loki for visualization and log aggregation.
  - **Configuration Management**: Centralized and environment-based configuration using `viper`.
- **Containerized & Easy to Deploy**:
  - Dockerized setup with `docker-compose` for all services.
  - `Makefile` with commands for building, testing, and running the application.

## 🛠️ Tech Stack

- **Language**: [Go](https://golang.org/)
- **Framework**: [Gin](https://gin-gonic.com/)
- **Databases**: [PostgreSQL](https://www.postgresql.org/), [MongoDB](https://www.mongodb.com/), [Redis](https://redis.io/)
- **Authentication**: [Goth](https://github.com/markbates/goth) for OAuth2
- **Configuration**: [Viper](https://github.com/spf13/viper)
- **Logging**: [Zap](https://github.com/uber-go/zap)
- **Containerization**: [Docker](https://www.docker.com/) & [Docker Compose](https://docs.docker.com/compose/)
- **Metrics**: [Prometheus](https://prometheus.io/)

## 🚀 Getting Started

### Prerequisites

- [Go](https://golang.org/doc/install) (v1.23 or newer)
- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
- [Infisical CLI](https://infisical.com/docs/cli/overview) (for secret management, as used in the Makefile) or willingness to manage environment variables manually.

### Installation

1.  **Clone the repository:**

    ```sh
    git clone https://github.com/LoveKhatri/aegis.git
    cd aegis
    ```

2.  **Set up environment variables:**
    This project uses Infisical for secret management. You can either set up an Infisical project or create a `.env` file in the root directory.

    Rename `.env.example` to `.env` and fill in the required values:

    ```sh
    mv .env.example .env
    ```

3.  **Run the services:**
    The easiest way to get started is with Docker Compose, which will spin up the backend and all required databases.

    ```sh
    make docker
    ```

    This command uses `infisical run` to inject secrets. If you are using a `.env` file, you may need to adjust the `docker-compose.yml` or load the variables into your shell before running `docker compose up`.

4.  **Run the application:**
    You can run the application in development mode using the Makefile:
    ```sh
    make dev
    ```
    This will start the server on `http://localhost:8080`.

## 📂 Project Structure

```
.
├── cmd/                  # Application entrypoint
├── config/               # Configuration files (Viper)
├── internal/             # Private application logic
│   ├── auth/             # Authentication services and logic
│   ├── server/           # Gin server setup, middleware, and routes
│   └── services/         # Connectors for external services (DBs, Kafka)
├── pkg/                  # Reusable packages (logger, metrics, ratelimit)
├── types/                # Shared data structures and types
├── docker-compose.yml    # Docker setup for all services
├── Dockerfile            # Dockerfile for the Go application
└── Makefile              # Helper commands for development
```

## ↔️ API Endpoints

The server exposes the following main endpoints:

- `GET /health`: Health check.
- `GET /auth/:provider`: Initiate OAuth2 flow (e.g., `/auth/google`).
- `GET /auth/:provider/callback`: OAuth2 callback URL.
- `POST /auth/logout`: Log out and clear the session.
- `GET /api/profile`: Example protected route to get user profile.

## ⚙️ Configuration

The application is configured through YAML files in the `/config` directory and environment variables. `Viper` loads configuration in the following order:

1.  `config/base.yaml`
2.  `config/{environment}.yaml` (e.g., `development.yaml`)
3.  Environment variables

See `config/base.yaml` for all available configuration options.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1.  Fork the repository.
2.  Create your feature branch (`git checkout -b feature/AmazingFeature`).
3.  Commit your changes (`git commit -m 'Add some AmazingFeature'`).
4.  Push to the branch (`git push origin feature/AmazingFeature`).
5.  Open a Pull Request.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
