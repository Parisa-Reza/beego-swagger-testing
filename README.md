# Swagger Testing API (Beego)

A simple Beego REST API that reads data from a local CSV file and exposes it through a Swagger-documented endpoint.

## Features

- Built with Beego v2
- Swagger/OpenAPI documentation
- Reads data from a CSV file
- Returns JSON responses
- Namespace-based routing

---

## Prerequisites

Make sure the following tools are installed:

- Go (1.20+ recommended)
- Bee CLI

### Install Bee CLI

```bash
go install github.com/beego/bee/v2@latest
```

Verify installation:

```bash
bee version
```

---

## Clone the Repository

```bash
git clone https://github.com/Parisa-Reza/beego-swagger-testing.git
cd swaggerTesting
```

---

## Install Dependencies

```bash
go mod tidy
```

---

## Generate Beego Comment Routers

This project uses Beego's comment-based routing.

Generate routers:

```bash
bee generate routers
```

This creates:

```text
routers/commentsRouter_controllers.go
```

---

## Generate Swagger Documentation

Generate Swagger documentation files:


```bash
bee run -gendoc=true -downdoc=true
```

The application will start on:

```text
http://localhost:8080/v1/data
```

---

## Swagger UI

Open the Swagger UI in your browser:

```text
http://localhost:8080/swagger/
```


---



---

## Development Workflow

Whenever you add or modify:

- `@router`
- `@Title`
- `@Description`
- `@Success`
- `@Param`

Run:

```bash
bee generate routers
bee generate docs
```

Then restart the application:

```bash
bee run
```



---

## License

This project is provided for learning and Swagger testing purposes.