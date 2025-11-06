# 🐳 DockHub

**DockHub** is a Docker container deployment orchestrator that enables zero-downtime rolling updates with automatic rollback capabilities. It automatically handles container deployments when new Docker images are pushed to your registry via webhook triggers.

## ✨ Features

- 🔄 **Zero-Downtime Deployments**: Rolling updates ensure your services remain available during deployments
- 🔐 **Docker Registry Authentication**: Secure authentication with private Docker registries
- 🏥 **Health Checks**: Automatic health check validation before completing deployments
- 🔙 **Automatic Rollback**: Automatically reverts to previous version if health checks fail
- 📊 **MongoDB Tracking**: Tracks image versions, containers, and deployment history
- 🌳 **Binary Tree Deployment Strategy**: Intelligent left/right node system for managing deployment versions
- 🐳 **Container Cloning**: Creates redundant containers during updates for high availability
- 📡 **Webhook-Driven**: Automated deployments triggered by Docker registry webhooks

## 🏗️ Architecture

DockHub uses a binary tree-based deployment strategy:

- **Left Node**: Represents the new image to be deployed (latest version)
- **Right Node**: Represents the currently running image with associated containers

The system performs rolling updates by:
1. Stopping old containers one by one
2. Creating new containers from the latest image
3. Performing health checks
4. Automatically rolling back on failure

## 📋 Prerequisites

- **Go** 1.23.4 or higher
- **Docker** Engine running locally or accessible
- **MongoDB** instance (local or remote)
- Access to a Docker registry (public or private)

## 🚀 Installation

### 1. Clone the Repository

```bash
git clone https://github.com/infrabyanubhav/dockhub.git
cd dockhub
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

Copy the example environment file and configure it:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
# Docker Registry Credentials
DOCKER_REGISTRY_USERNAME=your_username
DOCKER_REGISTRY_PASSWORD=your_password
DOCKER_REGISTRY_URL=https://your-registry.com

# MongoDB Configuration
MONGODB_URI=mongodb://localhost:27017
MONGODB_DB_NAME=dock

# Server Configuration
SERVER_PORT=1200
```

> ⚠️ **Important**: Never commit the `.env` file to version control. It's already included in `.gitignore`.

### 4. Run the Application

```bash
go run main.go
```

The server will start on port `1200` (or the port specified in `SERVER_PORT`).

## 📖 Usage

### Webhook Endpoint

DockHub listens for webhook events from your Docker registry. Configure your registry to send webhooks to:

```
POST http://your-server:1200/webhook
```

#### Webhook Payload Format

The webhook expects a JSON payload with the following structure:

```json
{
  "type": "push",
  "occur_at": 1234567890,
  "operator": "admin",
  "event_data": {
    "resources": [
      {
        "digest": "sha256:...",
        "tag": "latest",
        "resource_url": "registry.example.com/library/website:latest@sha256:..."
      }
    ],
    "repository": {
      "date_created": 1234567890,
      "name": "website",
      "namespace": "library",
      "repo_full_name": "library/website",
      "repo_type": "image"
    }
  }
}
```

### Deployment Flow

1. **Webhook Trigger**: Registry sends webhook when new image is pushed
2. **Image Pull**: DockHub authenticates and pulls the new image
3. **Version Tracking**: Stores image metadata in MongoDB
4. **Tree Creation**: Creates binary tree structure (left/right nodes)
5. **Rolling Update**: 
   - Stops old containers sequentially
   - Creates new containers from latest image
   - Performs health checks
   - Rolls back on failure
6. **Cleanup**: Removes temporary clone containers

## 🗂️ Project Structure

```
dockhub/
├── main.go                    # Application entry point
├── .env                       # Environment variables (not in git)
├── .env.example              # Environment template
├── go.mod                    # Go dependencies
│
├── db/                       # Database layer
│   ├── engine.go            # MongoDB connection and operations
│   └── models/              # Database models
│       └── models.go
│
├── internal/
│   ├── controller/          # Request controllers
│   │   └── containerExec.go # Container execution logic
│   │
│   ├── models/              # Application models
│   │   ├── credentials.go
│   │   ├── nodes.go
│   │   ├── tasklist.go
│   │   └── webhook.go
│   │
│   ├── process/             # Business logic
│   │   └── docker.go        # Docker initialization
│   │
│   ├── services/            # Service layer
│   │   ├── auth/           # Authentication
│   │   │   └── login.go
│   │   └── update/         # Update operations
│   │       ├── cloneContainer.go
│   │       ├── healthCheck.go
│   │       ├── rollBack.go
│   │       └── updateContainer.go
│   │
│   └── utils/              # Utility functions
│       ├── createTask.go
│       └── clearResources.go
│
└── nodes/                    # Binary tree node management
    ├── leftNode.go          # Left node (new image)
    ├── rightNode.go         # Right node (current image)
    └── childNodes.go        # Child node utilities
```

## 🔌 API Endpoints

### POST `/webhook`

Triggers a deployment when a new Docker image is pushed.

**Request Body:**
```json
{
  "type": "push",
  "event_data": {
    "resources": [...],
    "repository": {...}
  }
}
```

**Response:**
```json
{
  "status": "Webhook triggered successfully"
}
```

## 🛠️ Technologies Used

- **Go 1.23.4** - Programming language
- **Gin** - Web framework
- **Docker API** - Container management
- **MongoDB** - Data persistence
- **godotenv** - Environment variable management

## 🔒 Security Best Practices

- ✅ Credentials stored in environment variables (not hardcoded)
- ✅ `.env` file excluded from version control
- ✅ Docker registry authentication support
- ✅ Health check validation before deployment completion
- ⚠️ Rotate passwords regularly if previously exposed in git history

## 🧪 Health Checks

DockHub performs HTTP health checks on deployed containers:

- **Endpoint**: `http://localhost:80/health`
- **Method**: GET request via curl
- **Retries**: 5 attempts with 2-second intervals
- **Failure**: Triggers automatic rollback

Customize health check configuration in `internal/services/update/updateContainer.go`.

## 📝 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DOCKER_REGISTRY_USERNAME` | Docker registry username | - |
| `DOCKER_REGISTRY_PASSWORD` | Docker registry password | - |
| `DOCKER_REGISTRY_URL` | Docker registry URL | - |
| `MONGODB_URI` | MongoDB connection string | `mongodb://localhost:27017` |
| `MONGODB_DB_NAME` | MongoDB database name | `dock` |
| `SERVER_PORT` | Server port | `1200` |

## 🐛 Troubleshooting

### Docker Connection Issues
- Ensure Docker daemon is running: `docker ps`
- Check Docker socket permissions

### MongoDB Connection Issues
- Verify MongoDB is running: `mongosh` or `mongo`
- Check connection string in `.env` file

### Authentication Failures
- Verify registry credentials in `.env`
- Ensure registry URL is accessible
- Check network connectivity

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

[Specify your license here]

## 👤 Author

**InfraByAnubhav**

---

**Made with ❤️ for seamless Docker deployments**

