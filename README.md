# GoTodoAPI - Step-by-Step Guide (Beginner Friendly)

This README explains **exactly** how to create a Go project from
scratch, including folder structure, installation, and first API setup.

------------------------------------------------------------------------

## 1. Install Go

Download and install Go from the official website: - https://go.dev/dl

After installation, verify it:

    go version

You should see something like:

    go version go1.25 windows/amd64

------------------------------------------------------------------------

## 2. Create Your Project Folder

Example:

    C:\Users\YourName\Desktop\GoTodoAPI

Open this folder in **VS Code**.

------------------------------------------------------------------------

## 3. Initialize Go Module

Inside the project folder, run:

    go mod init gotodoapi

This creates a `go.mod` file (like .NET's csproj).

------------------------------------------------------------------------

## 4. Create `main.go`

In the project root, create a file:

    main.go

Add this code:

``` go
package main

import "fmt"

func main() {
    fmt.Println("Go API Starting...")
}
```

Run it to test:

    go run main.go

------------------------------------------------------------------------

## 5. Create Clean Folder Structure

Inside project root, create folders:

    internal/
       models/
       db/
       repositories/
       services/
       handlers/

You can create using command line:

    mkdir internal
    mkdir internal\models
    mkdir internal\db
    mkdir internal\repositories
    mkdir internal\services
    mkdir internal\handlers

------------------------------------------------------------------------

## 6. Create Todo Model

Create file:

    internal/models/todo.go

Add:

``` go
package models

import "time"

type Todo struct {
    ID          int       `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    IsCompleted bool      `json:"is_completed"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    IsDeleted   bool      `json:"is_deleted"`
}
```

------------------------------------------------------------------------

## 7. Install Gin (HTTP Web Framework)

Run:

    go get github.com/gin-gonic/gin

This will be used later to build API routes.

------------------------------------------------------------------------

## 8. Next Steps

You will create: - Database connection (`internal/db/connection.go`) -
Repository for database queries - Service for business logic - Handler
(controller) for API routes - Update main.go to start the API server

These steps will be added as we progress.

------------------------------------------------------------------------

## Summary

You now have: - Go installed - Project initialized with `go mod` - Clean
folder structure - Basic `main.go` - Todo model

Next we will continue building the API layer-by-layer.



crud GORM like Entity Framework Core

1) go get gorm.io/gorm
go get gorm.io/driver/postgres


2)