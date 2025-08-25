# E-commerce Application Backend

## Overview
This is the backend part of the e-commerce application built using Go. It provides a GraphQL API for managing products and integrates with PostgreSQL for data storage and Redis for caching.

## Project Structure
```
backend
├── cmd
│   └── main.go            # Entry point of the application
├── internal
│   ├── graphql
│   │   └── resolver.go    # GraphQL resolvers for handling product queries and mutations
│   ├── models
│   │   └── product.go      # Product model definition
│   ├── db
│   │   └── postgres.go     # PostgreSQL database connection and query execution
│   └── cache
│       └── redis.go       # Redis caching functions
├── go.mod                  # Go module definition
└── README.md               # Documentation for the backend
```

## Setup Instructions

1. **Install Go**: Make sure you have Go installed on your machine. You can download it from [golang.org](https://golang.org/dl/).

2. **Install PostgreSQL**: Ensure that PostgreSQL is installed and running. You can download it from [postgresql.org](https://www.postgresql.org/download/).

3. **Install Redis**: Make sure Redis is installed and running. You can download it from [redis.io](https://redis.io/download).

4. **Clone the Repository**: Clone the repository to your local machine.

5. **Navigate to the Backend Directory**:
   ```
   cd ecommerce-app/backend
   ```

6. **Install Dependencies**: Run the following command to install the necessary Go dependencies:
   ```
   go mod tidy
   ```

7. **Configure Database and Cache**: Update the database connection settings and Redis configuration in the appropriate files.

8. **Run the Application**: Start the application by running:
   ```
   go run cmd/main.go
   ```

## Usage
Once the application is running, you can access the GraphQL API at `http://localhost:8080/graphql`. Use a GraphQL client or playground to interact with the API.

## Contributing
Feel free to contribute to the project by submitting issues or pull requests.