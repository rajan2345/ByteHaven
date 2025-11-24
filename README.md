# ByteHaven

ByteHaven is a self-hostable file storage and sharing service, designed to be a secure and private alternative to public cloud storage. It provides a robust Go-based backend, S3-compatible object storage via Minio, and a containerized setup for easy deployment.

## Features

- **File Management**: Upload, download, and manage your files.
- **Folder Organization**: Create and structure your content with folders.
- **Secure Sharing**: Generate shareable links for files and folders.
- **User Authentication**: Secure user registration and login system.
- **Admin Dashboard**: Administrative functions for user management.
- **Quota Management**: Enforce storage quotas for users.
- **API Rate Limiting**: Protect the service from abuse.
- **Search**: Quickly find files and folders.
- **Usage Statistics**: View statistics about your storage usage.

## Technology Stack

- **Backend**: Go (Golang)
- **Object Storage**: Minio (S3-Compatible)
- **Database**: PostgreSQL (inferred from SQL migrations)
- **Containerization**: Docker & Docker Compose
- **API Specification**: OpenAPI (Swagger)

## Prerequisites

Before you begin, ensure you have the following installed on your system:
- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

## Getting Started

Follow these steps to get your ByteHaven instance up and running locally.

### 1. Clone the Repository

```bash
git clone <your-repository-url>
cd ByteHaven_Main
```

### 2. Configure Environment Variables

The system is configured using a `docker-compose.yml` file which likely relies on an environment file for configuration. Create a `.env` file in the project root.

```bash
touch .env
```

Populate the `.env` file with the necessary configuration for the database and Minio. You can use the following template:

```env
# PostgreSQL Configuration
POSTGRES_USER=bytehaven
POSTGRES_PASSWORD=secretpassword
POSTGRES_DB=bytehaven

# Minio Configuration
MINIO_ROOT_USER=minioadmin
MINIO_ROOT_PASSWORD=minioadmin

# Backend Server Port
BACKEND_PORT=8080
```
**Note**: Ensure these variables match the ones expected by your `docker-compose.yml` and backend configuration (`internal/config/config.go`).

### 3. Build and Run the Application

Use Docker Compose to build the images and start the services in detached mode.

```bash
docker-compose up --build -d
```

This command will:
- Build the Docker images for the backend and any other services defined.
- Start all services (backend, database, Minio) in the background.

### 4. Accessing the Services

Once the containers are running, you can access the services at the following default ports:
- **Backend API**: `http://localhost:8080`
- **Minio Console**: `http://localhost:9001` (Log in with the `MINIO_ROOT_USER` and `MINIO_ROOT_PASSWORD`)

## API Documentation

The backend API is documented using the OpenAPI specification. The specification file can be found at `docs/backend-open-api-spec.yaml`.

To view the interactive API documentation, you can use a tool like the [Swagger Editor](https://editor.swagger.io/) or run a local Swagger UI container and point it to the spec file.

## Running Tests

The project includes a suite of tests to ensure code quality and correctness.

### Go Tests

To run the Go unit and integration tests, navigate to the `backend` directory and run the test suite.

```bash
cd backend
go test -v ./...
```

## Project Structure

```
/
├── backend/          # Go backend source code
│   ├── cmd/          # Main application entry points
│   ├── internal/     # Core application logic (API, services, DB)
│   └── tests/        # Go test files
├── docker/           # Dockerfiles for building services
├── docs/             # Project documentation and API specs
├── minio-data/       # Local data volume for Minio (ignored by Git)
├── .env              # Environment variables (must be created)
└── docker-compose.yml # Docker Compose orchestration file
```
