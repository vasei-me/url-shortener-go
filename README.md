# URL Shortener Service

A simple, fast, and efficient URL shortening service built with Go.

## 📋 Features

- **🔗 URL Shortening**: Convert long URLs into short, easy-to-share codes
- **📊 Statistics**: Track number of accesses for each short URL
- **🔄 Full CRUD Operations**: Create, Read, Update, and Delete short URLs
- **⚡ Fast Redirects**: Instant 302 redirects to original URLs
- **🔒 Input Validation**: Validate URLs and ensure unique short codes
- **🌐 CORS Support**: Cross-origin requests enabled
- **💾 In-Memory Storage**: Fast access with thread-safe concurrency control

## 🚀 Quick Start

### Prerequisites

- Go 1.19 or higher
- Git

### Installation

1. Clone the repository:

```bash
git clone https://github.com/yourusername/url-shortener.git
cd url-shortener
```

2. Install dependencies:

```bash
go mod download
```

3. Run the server:

```bash
go run main.go
```

The server will start on `http://localhost:3000`

## 📖 API Documentation

### Base URL

```
http://localhost:3000
```

### Endpoints

#### 1. Create Short URL

**POST** `/api/shorten`

**Request:**

```json
{
  "url": "https://www.example.com/some/very/long/url/path"
}
```

**Response (201 Created):**

```json
{
  "id": "1744469821379564000",
  "url": "https://www.example.com/some/very/long/url/path",
  "shortCode": "abc123",
  "accessCount": 0,
  "createdAt": "2024-09-16T15:30:45.1234567+03:30",
  "updatedAt": "2024-09-16T15:30:45.1234567+03:30"
}
```

#### 2. Get URL Information

**GET** `/api/shorten/{shortCode}`

**Response (200 OK):**

```json
{
  "id": "1744469821379564000",
  "url": "https://www.example.com/some/very/long/url/path",
  "shortCode": "abc123",
  "accessCount": 5,
  "createdAt": "2024-09-16T15:30:45.1234567+03:30",
  "updatedAt": "2024-09-16T15:30:45.1234567+03:30"
}
```

#### 3. Update URL

**PUT** `/api/shorten/{shortCode}`

**Request:**

```json
{
  "url": "https://www.newexample.com/updated/url"
}
```

**Response (200 OK):**

```json
{
  "id": "1744469821379564000",
  "url": "https://www.newexample.com/updated/url",
  "shortCode": "abc123",
  "accessCount": 5,
  "createdAt": "2024-09-16T15:30:45.1234567+03:30",
  "updatedAt": "2024-09-16T15:45:30.9876543+03:30"
}
```

#### 4. Delete URL

**DELETE** `/api/shorten/{shortCode}`

**Response:** `204 No Content`

#### 5. Get URL Statistics

**GET** `/api/shorten/{shortCode}/stats`

**Response (200 OK):** Same as GET endpoint

#### 6. Redirect to Original URL

**GET** `/{shortCode}`

**Response:** `302 Found` with redirect to original URL

#### 7. Health Check

**GET** `/health`

**Response:**

```json
{
  "status": "OK"
}
```

#### 8. Homepage

**GET** `/`

**Response:** Welcome message and instructions

## 🛠️ Usage Examples

### Using cURL

```bash
# Create a short URL
curl -X POST http://localhost:3000/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.google.com"}'

# Get URL information
curl -X GET http://localhost:3000/api/shorten/abc123

# Update URL
curl -X PUT http://localhost:3000/api/shorten/abc123 \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.github.com"}'

# Delete URL
curl -X DELETE http://localhost:3000/api/shorten/abc123

# Get statistics
curl -X GET http://localhost:3000/api/shorten/abc123/stats

# Health check
curl http://localhost:3000/health
```

### Using PowerShell

```powershell
# Create short URL
$body = @{url = "https://www.example.com"} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:3000/api/shorten" `
  -Method Post -Body $body -ContentType "application/json"

# Redirect in browser
Start-Process "http://localhost:3000/abc123"
```

### Using Browser

1. Open `http://localhost:3000/` for instructions
2. Use `http://localhost:3000/{shortCode}` to redirect
3. Use `http://localhost:3000/health` for health check

## 🏗️ Project Structure

```
url-shortener/
├── main.go                 # Main application file
├── go.mod                  # Go module dependencies
├── go.sum                  # Dependency checksums
├── README.md               # This file
├── database/               # Database layer (optional)
│   └── database.go
├── handlers/               # HTTP handlers (optional)
│   └── url_handler.go
├── models/                 # Data models (optional)
│   └── url.go
└── utils/                  # Utility functions (optional)
    └── utils.go
```

## 🔧 Configuration

### Change Port

Edit `main.go` line 195:

```go
port := ":3000"  // Change to desired port
```

### Storage Options

Currently using in-memory storage. To persist data, consider:

1. SQLite database
2. PostgreSQL/MySQL
3. Redis cache

## 🧪 Running Tests

```bash
# Run the server
go run main.go

# In another terminal, test endpoints
./test_api.ps1  # PowerShell script
# or
./test_api.sh   # Bash script
```

## 📊 Technical Details

### Short Code Generation

- 6 characters long
- Characters: a-z, A-Z, 0-9 (62 possibilities)
- Total possible combinations: 62^6 ≈ 56.8 billion
- Automatically regenerated if collision occurs

### Concurrency

- Uses `sync.RWMutex` for thread-safe operations
- Multiple readers, single writer pattern
- Safe for high-concurrency environments

### Validation

- URL must start with `http://` or `https://`
- JSON request body validation
- Short code uniqueness validation

## 🐳 Docker Support

### Build and Run with Docker

```bash
# Build the Docker image
docker build -t url-shortener .

# Run the container
docker run -p 3000:3000 url-shortener

# Or use docker-compose
docker-compose up
```

### Dockerfile

```dockerfile
FROM golang:1.19-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main .

EXPOSE 3000

CMD ["./main"]
```

## 🔍 Monitoring

### Health Check

```bash
curl http://localhost:3000/health
```

Returns: `{"status": "OK"}`

### Access Logs

All requests are logged to stdout with:

- Timestamp
- HTTP method
- Endpoint
- Status code
- Response time

## 🚀 Deployment

### 1. Build for Production

```bash
go build -o url-shortener
```

### 2. Run as Service (Linux)

```bash
# Create systemd service
sudo nano /etc/systemd/system/url-shortener.service

[Unit]
Description=URL Shortener Service
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/url-shortener
ExecStart=/opt/url-shortener/url-shortener
Restart=always

[Install]
WantedBy=multi-user.target

# Enable and start
sudo systemctl enable url-shortener
sudo systemctl start url-shortener
```

### 3. Environment Variables (Future)

```bash
export PORT=8080
export DATABASE_URL="sqlite://urls.db"
export MAX_URL_LENGTH=2000
```

## 📈 Future Enhancements

### Planned Features

- [ ] Database persistence (SQLite/PostgreSQL)
- [ ] User authentication
- [ ] Custom short codes
- [ ] URL expiration dates
- [ ] Advanced analytics (referrers, browsers, locations)
- [ ] Rate limiting
- [ ] Web dashboard
- [ ] Bulk URL shortening
- [ ] API key authentication

### Performance Optimizations

- [ ] Redis caching
- [ ] Connection pooling
- [ ] CDN integration
- [ ] Load balancing

Project URL: https://roadmap.sh/projects/url-shortening-service
