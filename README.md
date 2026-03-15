# Multi Tenant API

An application that manages multiple tenants securely.
Multi-tenant REST API in Go

# Project Setup
## Local setup
#### Requirements
* Go >= 1.26
* Make

1. install dependencies

```bash
make init
make tidy
```
2. configure environment

All variables have defaults so you can run the app without setting anything. See `.env.example` for available variables. To override:
```bash
export JWT_SECRET=your-secret
export DATABASE_DSN=local.db
...
```

3. run the project

```bash
make run
```

4. build the binary

```bash
make build
```

## Docker setup

1. build the docker image

```bash
make docker-build
```

2. run with docker

```bash
make docker-run
```

## Unit test

* run unit test

```bash
make test
```

* run test race

```bash
make test-race
```

* test coverage

```bash
make test-coverage
```

## e2e test

* run end-to-end integration tests

```bash
make test-e2e
```

## Vulnerability check

```bash
make govulncheck
```

## Linting

```bash
make tool-lint
make lint
```

## Mock
* generate mocks

```bash
make tool-mock
make mock
```

## Seed Data

The application automatically seeds a memory database on startup for testing:

| Email | Password | Tenant | Role |
| :--- | :--- | :--- | :--- |
| admin@tenant1.com | password | tenant-1 | admin |
| viewer@tenant1.com | password | tenant-1 | viewer |
| admin@tenant2.com | password | tenant-2 | admin |

## APIs

| Method | Endpoint                          | Description                             |
| :--- |:----------------------------------|:----------------------------------------|
| POST | /auth/login                       | Authenticates a user and returns a JWT  |
| GET | /tenants/{tenantID}/projects      | Retrieves all projects for a tenant     |
| POST | /tenants/{tenantID}/projects      | Creates a new project (Admin only)      |
| GET | /tenants/{tenantID}/projects/{id} | Retrieves a specific project            |
| DELETE | /tenants/{tenantID}/projects/{id} | Deletes a specific project (Admin only) |
| GET | /health                           | API health check                        |

### Authentication (Login)

This API authenticates a user and returns a JWT.

#### Request

```json
{
  "email": "admin@tenant1.com",
  "password": "password"
}
```

| Field | Type | Description | Required |
| :--- | :--- | :--- | :--- |
| `email` | string | The user's email address | Required |
| `password` | string | The user's password | Required |

#### Response

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

*Note: All endpoints below require the JWT to be passed in the `Authorization` header as a Bearer token.*

### Retrieve Projects

This API retrieves all projects scoped to the authenticated user's tenant.

#### Parameters:

| Parameter | Type | Description | Required |
| :--- | :--- | :--- | :--- |
| `tenantID` | string | The ID of the tenant | Required |

#### Response

```json
{
  "data": [
    {
      "id": "proj-1",
      "name": "Project 1",
      "created_at": "2023-10-25T10:00:00Z"
    },
    {
      "id": "proj-2",
      "name": "Project 2",
      "created_at": "2023-10-25T11:00:00Z"
    }
  ],
  "meta": {
    "total": 2
  }
}
```

### Create Project

This API creates a new project. **Requires Admin role.**

#### Request

```json
{
  "name": "New Project"
}
```

| Field | Type | Description | Required |
| :--- | :--- | :--- | :--- |
| `name` | string | The name of the project | Required |

#### Parameters:

| Parameter | Type | Description | Required |
| :--- | :--- | :--- | :--- |
| `tenantID` | string | The ID of the tenant | Required |

#### Response

Status: 201 Created

```json
{
  "data": {
    "id": "a4b2e4c7-df4f-4e68-9952-57e1b3c4a6a9",
    "name": "New Project",
    "created_at": "2023-10-25T12:00:00Z"
  }
}
```

### Retrieve a Specific Project

This API retrieves a specific project by its ID.

#### Parameters:

| Parameter | Type | Description | Required |
| :--- | :--- | :--- | :--- |
| `tenantID` | string | The ID of the tenant | Required |
| `id` | string | The ID of the project to fetch | Required |

#### Response

```json
{
  "data": {
    "id": "proj-1",
    "name": "Project 1",
    "created_at": "2023-10-25T10:00:00Z"
  }
}
```

### Delete Project

This API deletes a specific project by its ID. **Requires Admin role.**

#### Parameters:

| Parameter | Type | Description | Required |
| :--- | :--- | :--- | :--- |
| `tenantID` | string | The ID of the tenant | Required |
| `id` | string | The ID of the project to delete | Required |

#### Responses

* Status: **204 No Content**

* If the user attempts to access a different tenant ID:
Status: **403 Forbidden**

* If the user lacks Admin permissions:
Status: **403 Forbidden**

## Future Improvements
* The current role checking middleware is fine for simple "admin vs viewer" rules, but for resource level permissions and dynamic roles, I'd drop in Casbin or another RBAC engine.
* SQLite is great for a fast demo, but in a real environment, I'd swap this to Postgres.
* I'd put a rate limiter on the login and tenant endpoints to prevent brute forcing.
* I'd wire up OpenTelemetry, Prometheus, and Grafana to get actual tracing and metrics on database latency and API error rates.
* Add versioning to the API to handle future breaking changes.
* The `GET` endpoints currently return all records. For scale, I'd implement cursor based pagination and allow query parameters for filtering and sorting.
