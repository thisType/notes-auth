# Gin REST API Learning Project

A small Go REST API project built to learn Gin and common backend development practices. It explores API organization, authentication and authorization, custom middleware, service and repository layers, and persisting users in MongoDB.

## Project structure

The API starts from `cmd/api`. Application code lives under `internal`, keeping implementation details within the project.

```text
.
├── cmd/
│   └── api/
│       └── main.go
└── internal/
    ├── db/           # MongoDB connection and database setup
    ├── middleware/   # Authentication, authorization, and request middleware
    ├── repo/         # MongoDB queries and persistence
    ├── services/     # Application logic
    ├── handlers/     # HTTP handlers
    ├── models/       # Data models
    └── routes/       # Route registration
