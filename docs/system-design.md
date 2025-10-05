# 🏗️ System Architecture & Design

## Table of Contents
- [Overview](#overview)
- [System Architecture](#system-architecture)
- [Backend Architecture](#backend-architecture)
- [Frontend Architecture](#frontend-architecture)
- [Database Design](#database-design)
- [Security Architecture](#security-architecture)
- [Performance Optimizations](#performance-optimizations)
- [Scalability Considerations](#scalability-considerations)

## Overview

The File Vault System is designed as a modern, scalable, and secure file storage solution using a microservices-oriented architecture with clear separation of concerns.

### Key Design Principles
- **Separation of Concerns**: Clear boundaries between layers
- **Security First**: Defense in depth approach
- **Scalability**: Horizontal scaling capabilities
- **Performance**: Optimized for high throughput
- **Maintainability**: Clean code architecture
- **Testability**: Comprehensive test coverage

## 🏗️ Architecture

```mermaid
graph TB
    subgraph "Frontend"
        React[React + TypeScript]
        Vite[Vite Build Tool]
    end
    
    subgraph "Backend"
        API[REST API - Gin]
        Auth[JWT Auth]
        Services[Business Logic]
        Storage[File Storage]
    end
    
    subgraph "Database"
        PG[(PostgreSQL)]
    end
    
    React --> API
    API --> Auth
    API --> Services
    Services --> Storage
    Services --> PG
```

## Backend Architecture

### Layered Architecture

```
backend/
├── cmd/                    # Application entry points
│   └── server/            # Main server application
├── internal/              # Private application code
│   ├── api/              # HTTP layer
│   │   ├── handlers/     # Request handlers
│   │   ├── middleware/   # HTTP middleware
│   │   └── routes/       # Route definitions
│   ├── config/           # Configuration management
│   ├── database/         # Database connections
│   ├── models/           # Domain models
│   ├── services/         # Business logic
│   └── utils/            # Utility functions
└── migrations/           # Database migrations
```

### Core Components

#### 1. API Layer (`internal/api`)
- **Responsibilities**: HTTP request/response handling
- **Key Components**:
  - Request validation
  - Response formatting
  - Error handling
  - Middleware chain

#### 2. Service Layer (`internal/services`)
- **Responsibilities**: Business logic implementation
- **Services**:
  - `AuthService`: Authentication and authorization
  - `FileService`: File operations and deduplication
  - `StorageService`: Physical file storage
  - `SearchService`: Advanced search functionality
  - `AdminService`: Administrative operations

#### 3. Data Layer (`internal/models`)
- **Responsibilities**: Data structures and database interactions
- **Models**:
  - `User`: User accounts and profiles
  - `File`: File metadata and references
  - `FileContent`: Deduplicated file content
  - `Folder`: Folder hierarchy
  - `Share`: Sharing permissions
  - `AuditLog`: Activity tracking

### Request Flow

```mermaid
sequenceDiagram
    participant Client
    participant Router
    participant Middleware
    participant Handler
    participant Service
    participant Database
    participant Storage
    
    Client->>Router: HTTP Request
    Router->>Middleware: Route to handler
    Middleware->>Middleware: Auth, RateLimit, CORS
    Middleware->>Handler: Validated request
    Handler->>Service: Business logic
    Service->>Database: Query/Update
    Service->>Storage: File operations
    Storage-->>Service: File data
    Database-->>Service: Query results
    Service-->>Handler: Response data
    Handler-->>Client: HTTP Response
```

## Frontend Architecture

### Component Architecture

```
frontend/src/
├── components/           # Reusable UI components
│   ├── common/          # Generic components
│   ├── file/            # File-specific components
│   ├── auth/            # Authentication components
│   └── admin/           # Admin components
├── pages/               # Page components
├── services/            # API integration
├── hooks/               # Custom React hooks
├── contexts/            # React contexts
├── utils/               # Utility functions
└── types/               # TypeScript definitions
```

### State Management

```mermaid
graph LR
    subgraph "Global State"
        AuthContext[Auth Context]
        ThemeContext[Theme Context]
    end
    
    subgraph "Local State"
        ComponentState[Component State]
        FormState[Form State]
    end
    
    subgraph "Server State"
        ReactQuery[React Query Cache]
    end
    
    API[API] --> ReactQuery
    ReactQuery --> ComponentState
    AuthContext --> ComponentState
```

### Key Design Patterns

1. **Container/Presenter Pattern**: Separation of logic and presentation
2. **Custom Hooks**: Reusable stateful logic
3. **Context API**: Global state management
4. **React Query**: Server state management
5. **Code Splitting**: Dynamic imports for performance

## Database Design

### Entity Relationship Diagram

```mermaid
erDiagram
    USERS ||--o{ FILES : uploads
    USERS ||--o{ FOLDERS : creates
    USERS ||--o{ AUDIT_LOGS : generates
    FILES ||--|| FILE_CONTENTS : references
    FILES }o--|| FOLDERS : belongs_to
    FILES ||--o{ SHARES : has
    FILES ||--o{ FILE_TAGS : has
    USERS ||--o{ USER_SESSIONS : has
    
    USERS {
        uuid id PK
        string email UK
        string password_hash
        string role
        timestamp created_at
        bigint storage_used
        bigint storage_quota
    }
    
    FILE_CONTENTS {
        uuid id PK
        string hash UK
        bigint size
        string mime_type
        int reference_count
        timestamp created_at
    }
    
    FILES {
        uuid id PK
        uuid user_id FK
        uuid content_id FK
        uuid folder_id FK
        string filename
        timestamp uploaded_at
        boolean is_public
        int download_count
    }
    
    FOLDERS {
        uuid id PK
        uuid user_id FK
        uuid parent_id FK
        string name
        timestamp created_at
    }
    
    SHARES {
        uuid id PK
        uuid file_id FK
        uuid shared_with_user_id FK
        string permission
        timestamp created_at
    }
```

### Database Indexes

```sql
-- Performance indexes
CREATE INDEX idx_files_user_id ON files(user_id);
CREATE INDEX idx_files_folder_id ON files(folder_id);
CREATE INDEX idx_files_content_id ON files(content_id);
CREATE INDEX idx_file_contents_hash ON file_contents(hash);
CREATE INDEX idx_files_filename ON files(filename);
CREATE INDEX idx_files_uploaded_at ON files(uploaded_at);
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

-- Full-text search index
CREATE INDEX idx_files_fulltext ON files USING gin(to_tsvector('english', filename));
```

## Security Architecture

### Security Layers

```mermaid
graph TB
    subgraph "Network Security"
        HTTPS[HTTPS/TLS]
        Firewall[Firewall Rules]
    end
    
    subgraph "Application Security"
        JWT[JWT Authentication]
        RBAC[Role-Based Access]
        InputVal[Input Validation]
        RateLimit[Rate Limiting]
    end
    
    subgraph "Data Security"
        Encryption[Encryption at Rest]
        Hashing[Password Hashing]
        Dedup[Secure Deduplication]
    end
    
    HTTPS --> JWT
    JWT --> RBAC
    RBAC --> InputVal
    InputVal --> RateLimit
    RateLimit --> Encryption
    Encryption --> Hashing
    Hashing --> Dedup
```

### Security Features

1. **Authentication**
   - JWT-based authentication
   - Refresh token rotation
   - Session management

2. **Authorization**
   - Role-based access control (RBAC)
   - Resource-level permissions
   - API endpoint protection

3. **Data Protection**
   - bcrypt password hashing
   - SHA-256 file hashing
   - SQL injection prevention
   - XSS protection

4. **Rate Limiting**
   - Per-user API limits
   - DDoS protection
   - Brute force prevention

## Performance Optimizations

### Backend Optimizations

1. **Database Optimization**
   - Connection pooling
   - Query optimization
   - Proper indexing
   - Prepared statements

2. **File Operations**
   - Streaming for large files
   - Async file processing
   - Content-based deduplication
   - Efficient storage structure

3. **Caching Strategy**
   - Redis for session management
   - Query result caching
   - Static asset caching
   - CDN integration ready

### Frontend Optimizations

1. **Bundle Optimization**
   - Code splitting
   - Tree shaking
   - Lazy loading
   - Asset compression

2. **Runtime Performance**
   - React.memo for components
   - Virtual scrolling for lists
   - Debounced search
   - Optimistic updates

## Scalability Considerations

### Horizontal Scaling

```mermaid
graph LR
    subgraph "Load Balancer"
        LB[Nginx/HAProxy]
    end
    
    subgraph "Application Servers"
        API1[API Server 1]
        API2[API Server 2]
        API3[API Server 3]
    end
    
    subgraph "Database Cluster"
        Master[(Master DB)]
        Replica1[(Replica 1)]
        Replica2[(Replica 2)]
    end
    
    subgraph "Storage"
        S3[Object Storage]
    end
    
    LB --> API1
    LB --> API2
    LB --> API3
    API1 --> Master
    API2 --> Master
    API3 --> Master
    Master --> Replica1
    Master --> Replica2
    API1 --> S3
    API2 --> S3
    API3 --> S3
```

### Scaling Strategies

1. **Application Layer**
   - Stateless design
   - Container orchestration (Kubernetes)
   - Auto-scaling based on metrics

2. **Database Layer**
   - Read replicas for queries
   - Connection pooling
   - Database sharding (future)

3. **Storage Layer**
   - Cloud object storage (S3, Azure Blob)
   - CDN for static assets
   - Distributed file system

### Future Enhancements

1. **Microservices Architecture**
   - Separate file service
   - Independent auth service
   - Search service extraction

2. **Message Queue Integration**
   - Async file processing
   - Event-driven architecture
   - Background job processing

3. **Advanced Features**
   - Real-time collaboration
   - Version control for files
   - Advanced analytics
   - Machine learning integration

## Monitoring & Observability

### Monitoring Stack

```mermaid
graph TB
    subgraph "Application"
        App[Application]
        Metrics[Metrics Endpoint]
        Logs[Structured Logs]
    end
    
    subgraph "Collection"
        Prometheus[Prometheus]
        Loki[Loki]
        Jaeger[Jaeger]
    end
    
    subgraph "Visualization"
        Grafana[Grafana Dashboard]
    end
    
    App --> Metrics
    App --> Logs
    Metrics --> Prometheus
    Logs --> Loki
    App --> Jaeger
    Prometheus --> Grafana
    Loki --> Grafana
    Jaeger --> Grafana
```

### Key Metrics

- **System Metrics**: CPU, Memory, Disk I/O
- **Application Metrics**: Request rate, Response time, Error rate
- **Business Metrics**: User registrations, File uploads, Storage usage
- **Custom Metrics**: Deduplication ratio, Search performance

## Conclusion

This architecture provides a solid foundation for a scalable, secure, and maintainable file vault system. The modular design allows for easy extension and modification as requirements evolve.
