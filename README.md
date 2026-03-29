# TaskTracker-CLI

## Description

TaskTracker-CLI is a command-line interface (CLI) application developed in Go for task management. The system provides a multi-user environment where each account maintains its own isolated records, ensuring local data persistence and securing access credentials through cryptographic hash functions.

## Build Instructions

To compile the binary from source, [Go](https://go.dev/doc/install) (version 1.16 or higher) is required.
Execute the following command in the project's root directory:

```bash
go build -o task-cli main.go
```

This will generate the `task-cli` executable file.

## Usage

Interaction with the application is performed directly through the terminal. The primary commands are detailed below:

```bash
# Register a user in the system
./task-cli register "my_user" "my_password"

# Authenticate and establish a persistent local session
./task-cli login "my_user" "my_password"

# Create a new task record
./task-cli add "Learn Go concurrency"

# Query the list of tasks associated with the active user
./task-cli list

# Update the status of a specific task using its identifier (ID)
./task-cli mark-in-progress 1
./task-cli mark-done 1

# Delete a task record
./task-cli delete 1
```

## Project Origin

This project was developed as an implementation of the technical requirements from the [Task Tracker](https://roadmap.sh/projects/task-tracker) challenge by **roadmap.sh**.

In addition to the base requirements, the following extended features were implemented:

- Multi-user architecture.
- Authentication system with password hashing (SHA-256).
- Local storage persistence and session management.

## License

This project is licensed under the [MIT License](LICENSE).

## Autor

**Cristian De Abreu**

- [LinkedIn](https://linkedin.com/in/cristiandeabreu-dev)
- [GitHub](https://github.com/cristian907)
