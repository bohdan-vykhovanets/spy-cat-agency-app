# Spy Cat Agency API

This repository contains the backend API for the Spy Cat Agency (SCA) management application.

## Features

-   **Cats Management**: CRUD operations for spy cats.
-   **Missions & Targets**: Full lifecycle management for missions and their associated targets.
-   **Containerized**: The entire application and its database are containerized with Docker for easy and reproducible setup.
-   **API Documentation**: Live, auto-generated API documentation is available via Swagger UI.

## Prerequisites

To run this project, you will need the following tools installed on your system:
*   [Go](https://golang.org/doc/install) (v1.25)
*   [Docker](https://docs.docker.com/get-docker/) & [Docker Compose](https://docs.docker.com/compose/install/)
*   [GNU Make](https://www.gnu.org/software/make/)

## Installation & Usage

### 1. Set Up the Environment

This command will start the PostgreSQL database container in the background and run the necessary database migrations.

```bash
make setup
```

### 2. Run the Application

This command will generate the Swagger documentation, build the application's Docker image, and start the API server.

```bash
make run
```

The API server will be running on `http://localhost:8080`.

To stop the application and remove the containers, you can run:
```bash
make stop
```

## API Documentation

Once the application is running, a full, interactive API documentation is available via Swagger UI at the following URL:

**[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)**

You can use this interface to explore all available endpoints and test them directly from your browser.

## Environment Configuration

The application can be configured via a configuration file and environment variables.

*   `config.yaml`: Contains default configuration values suitable for local development.
*   `.env`: Used to override values from `config.yaml`, especially for secrets or for Docker networking. The `DATABASE_HOST` is set here to `db` to allow the application container to connect to the database container.

Viper is used to manage configuration, with environment variables taking precedence over the YAML file.

## Project Structure

```
spy-cat-agency/
├── /assets/migrations/  # SQL migration files
├── cmd/server/          # Main application entry point
├── docs/                # Auto-generated Swagger files
├── internal/
│   ├── database/        # Database connection helper
│   ├── handlers/        # HTTP handlers (Gin)  
│   ├── models/          # Core data structures
│   ├── repository/      # Database access and SQL queries
│   └── service/         # Business logic
├── Makefile             # For simplifying common tasks
├── Dockerfile           # For building the application image
└── docker-compose.yml   # For orchestrating the services
```
