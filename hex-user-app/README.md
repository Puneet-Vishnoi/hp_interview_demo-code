# Hexagonal Architecture in Go (Ports and Adapters)

**Hexagonal Architecture**, also known as the **Ports and Adapters** architecture, is a design pattern introduced by **Alistair Cockburn**. It aims to **isolate the core business logic** (domain) of an application from external systems like databases, web frameworks, messaging queues, or UIs.

---

## 🔧 Core Idea

The app's core functionality (**domain**) should **not depend on external technologies**.  
Instead, external systems **"plug into"** the application via **ports and adapters**,  
like plugging a USB device into a port.

---

## 🧱 Key Components

### 1. **Domain (Application Core)**  
- Contains business logic, entities, use cases, and interfaces (ports).  
- It’s the **innermost** and most **technology-agnostic** layer.

---

### 2. **Ports (Interfaces)**  
- Define the ways the application communicates with the outside world.

#### Two types:
- **Inbound Ports** – Interfaces called by external actors  
  (e.g., API, CLI, message consumer).
- **Outbound Ports** – Interfaces the core uses to call external systems  
  (e.g., DB, email, S3).

---

### 3. **Adapters**  
- Concrete implementations of ports.

#### Two types:
- **Inbound Adapters** – Implement inbound ports.  
  Examples: HTTP handler, CLI, gRPC server.
- **Outbound Adapters** – Implement outbound ports.  
  Examples: DB repository, external API client.

---

### 🔁 Dependency Rule:
Adapters → Ports → Domain


- **Outer layers depend on inner layers**
- **Inner layers never import or reference outer layers**

---

## 🧱 Key Components

| Layer        | Description                                                                 |
|--------------|-----------------------------------------------------------------------------|
| **Domain**   | Business logic, entities, and port interfaces                               |
| **Ports**    | Interfaces the core exposes to and uses from the outer world (inbound/outbound) |
| **Adapters** | Implementations of ports — e.g., HTTP handlers, DB repositories             |
| **App**      | Application services that orchestrate business logic using domain + ports   |
| **pkg**      | Shared utility packages like logger, config, DB                             |

---

## 📁 Project Structure

hex-user-app/
├── cmd/
│   └── main.go                   # App entry point
├── internal/
│   ├── domain/
│   │   ├── entity/               # User entity
│   │   │   └── user.go
│   │   └── ports/                # Inbound & outbound interfaces
│   │       ├── user_service.go
│   │       └── user_repo.go
│   │
│   │── application/              # Business logic
│   │       └── user_service.go
│   │
│   ├── adapters/
│   │   ├── http/                 # HTTP handler (inbound adapter)
│   │   │   └── handler.go
│   │   └── postgres/             # DB adapter (outbound)
│   │       └── user_repo.go
├── go.mod
└── go.sum
