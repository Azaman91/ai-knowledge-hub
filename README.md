# AI Knowledge Hub

Backend service for managing documents and knowledge.

## About

AI Knowledge Hub is a REST API written in Go.
It allows users to create, retrieve, update and delete documents.

## Tech Stack

- Go
- PostgreSQL
- Docker
- REST API

## Features

- Create documents
- Get all documents
- Get document by ID
- Update documents
- Partially update documents
- Delete documents
- Graceful server shutdown
- HTTP logging middleware

## Project Structure

```text
ai-knowledge-hub/
├── cmd/
├── internal/
│   └── document/
├── migrations/
├── docker-compose.yml
├── go.mod
└── README.md
