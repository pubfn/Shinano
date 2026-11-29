# Shinano

Shinano is a reverse engineering project focused on reproducing selected parts of the server-side behaviour expected by the original game client. The work involves examining client-server communication, understanding protobuf messages, and implementing the corresponding game logic and database operations.

I initially started the project as a way to learn Go through something more substantial than small exercises. It was primarily a learning project rather than an attempt to create a complete server or a public service.

## Project approach

The goal was never to recreate the entire original server or provide a fully featured experience for other players. Instead, the focus was on understanding how the original client communicates with its server and implementing enough functionality to reproduce the systems I wanted to explore.

Full protobuf coverage was intentionally out of scope. Some requests have proper protobuf structures and corresponding game logic, while others use predefined or minimal responses. This was a deliberate decision: implementing every message was unnecessary for the project's purpose.

A few things that define the project:

- Designed around a single local commander rather than multiple players or public hosting.
- SQLite3 is used as the central storage for game state, keeping everything in one local database for simpler setup and deployment.
- Database migrations are used to manage changes to the storage structure.
- Static game data is kept separate from runtime state and loaded from JSON.
- Protobuf messages and SQL operations are implemented where needed to support the selected game systems.
- Minimal or predefined protobuf responses are used for systems that do not require actual game logic.

## Implemented functionality

The following systems have working implementations:

- **Gacha** — ship construction, build results, and persistent build state.
- **Fleet Dock** — fleet formation management, including saving and retrieving fleet compositions.
- **Ship Skins** — skin purchasing, skin list retrieval, and applying skins to ships.
- **Story Mode** — chapter progression, map initialization, movement, and completion, with progress stored in the database.

All implemented systems share the same SQLite database, so their state remains consistent and persists between restarts.

## Project outcome

The main learning objectives have been achieved. The project provided practical experience with Go, reverse engineering client-server communication, protobuf serialization and deserialization, SQL queries, database transactions, and persistent state management.

The implemented protobuf handlers and SQL operations cover the functionality I originally set out to reproduce. Further implementation is possible, but expanding the project into a complete server is outside its original scope.

## Architecture

```text
Shinano
├── cfg                 # Static game data and configuration
├── constructor         # Request handlers and protobuf response builders
│   └── zero_proto      # Predefined responses for systems without game logic
├── db                  # SQLite initialization and migrations
├── packets             # Packet parsing, building and dispatch
└── repository          # Game state and database operations
```
