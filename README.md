# E-commerce Application

This project is an e-commerce application built with a Go backend, a React frontend, GraphQL for the API, PostgreSQL for the database, and Redis for caching.

## Architecture

- **Backend**: The backend is developed in Go and serves as the API for the application. It handles requests, interacts with the database, and manages caching.
- **Frontend**: The frontend is built using React and communicates with the backend via GraphQL. It provides a user-friendly interface for browsing and purchasing products.

## Technologies Used

- **Go**: Backend programming language.
- **React**: Frontend library for building user interfaces.
- **GraphQL**: API query language for fetching data.
- **PostgreSQL**: Relational database for storing product information.
- **Redis**: In-memory data structure store used for caching.

## Setup Instructions

### Backend

1. Navigate to the `backend` directory.
2. Run `go mod tidy` to install dependencies.
3. Set up your PostgreSQL database and configure the connection in `internal/db/postgres.go`.
4. Start the server by running `go run cmd/main.go`.

### Frontend

1. Navigate to the `frontend` directory.
2. Run `npm install` to install dependencies.
3. Start the development server with `npm start`.

## Usage

- Access the frontend application in your browser at `http://localhost:3000`.
- The backend API can be accessed at `http://localhost:8080/graphql`.

## Contributing

Contributions are welcome! Please open an issue or submit a pull request for any improvements or bug fixes.

## License

This project is licensed under the MIT License.