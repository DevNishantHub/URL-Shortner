
# URL Shortener in Go

A simple and lightweight URL shortener built with Go and Redis. This project demonstrates how to build a functional URL shortening service with minimal dependencies.

## Features

- 🔗 Shorten long URLs into compact, shareable links
- ⚡ Fast URL redirects using Redis for storage
- 🎨 Simple HTML interface for URL submission
- 🔀 Random 8-character short URL generation
- 💾 Persistent storage with Redis

## Tech Stack

- **Go** - Backend server and routing
- **Redis** - Key-value storage for URL mappings
- **HTML Templates** - Simple frontend interface

## Prerequisites

Before running this project, make sure you have the following installed:

- Go 1.16 or higher
- Redis server

## Installation

1. **Clone the repository**
```bash
git clone https://github.com/devnishanthub/url-shortener-go.git
cd url-shortener-go
```

2. **Install dependencies**
```bash
go mod init url-shortener
go get github.com/go-redis/redis/v8
```

3. **Start Redis server**
```bash
redis-server
```

4. **Run the application**
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## Usage

1. Open your browser and navigate to `http://localhost:8080`
2. Enter a long URL in the input field
3. Click "Shorten" to generate a short URL
4. Copy and share the shortened link
5. Access the shortened URL to be redirected to the original link

## How It Works

### URL Shortening Flow

1. User submits a long URL through the web form
2. Server generates a random 8-character hexadecimal string
3. The mapping (short_key → long_url) is stored in Redis
4. User receives the shortened URL

### URL Redirection Flow

1. User visits the shortened URL (e.g., `http://localhost:8080/abc12345`)
2. Server extracts the short key from the path
3. Redis lookup retrieves the original long URL
4. Server redirects user to the original URL

## Code Structure

```
.
├── main.go           # Main application file
└── README.md         # Project documentation
```

### Key Functions

- `mainHandler()` - Routes requests to home or redirect handler
- `homeHandler()` - Displays form and processes URL shortening
- `redirectHandler()` - Handles short URL lookups and redirects
- `randomPattern()` - Generates random 8-character short keys

## Configuration

Default configuration:
- **Server Port:** 8080
- **Redis Address:** localhost:6379
- **Short URL Length:** 8 characters

To modify these settings, edit the variables in `main.go`:

```go
// Change Redis address
rdb = redis.NewClient(&redis.Options{
    Addr: "your-redis-host:6379",
})

// Change server port
http.ListenAndServe(":9090", mux)

// Change short URL length
shortUrl := randomPattern(10) // 10-character URLs
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Display home page with URL form |
| POST | `/` | Submit long URL for shortening |
| GET | `/{shortKey}` | Redirect to original long URL |

## Error Handling

- **404 Not Found** - Returned when short URL doesn't exist in database
- **500 Internal Server Error** - Returned when Redis connection fails

## Limitations & Future Improvements

### Current Limitations
- No URL validation
- No expiration time for URLs
- No analytics or click tracking
- No custom short URL support
- No authentication or rate limiting

### Potential Enhancements
- [ ] Add URL validation before shortening
- [ ] Implement TTL (Time To Live) for URLs
- [ ] Add click analytics and statistics
- [ ] Support custom short URL aliases
- [ ] Add REST API endpoints
- [ ] Implement user authentication
- [ ] Add rate limiting to prevent abuse
- [ ] Create a proper frontend with CSS
- [ ] Add database migration support
- [ ] Implement URL preview feature

## Testing

Test the application manually:

1. **Shorten a URL:**
```bash
curl -X POST http://localhost:8080/ -d "long_url=https://www.example.com/very/long/url/here"
```

2. **Check Redis storage:**
```bash
redis-cli
> KEYS *
> GET <short_key>
```

3. **Test redirection:**
```bash
curl -L http://localhost:8080/<short_key>
```

## Troubleshooting

**Redis connection failed:**
- Ensure Redis server is running: `redis-cli ping`
- Check Redis is listening on localhost:6379

**Port already in use:**
- Change the port in `main.go` or kill the process using port 8080

**Module errors:**
- Run `go mod tidy` to resolve dependencies

## Learning Outcomes

Building this project taught me:
- HTTP server creation and routing in Go
- Redis integration for fast key-value storage
- HTML templating in Go
- Form handling and HTTP methods
- Context usage in Go
- Random string generation
- HTTP redirects and status codes

## Contributing

Contributions are welcome! Feel free to:
- Report bugs
- Suggest new features
- Submit pull requests

## License

This project is open source and available under the MIT License.

## Connect

- GitHub: [devnishanthub](https://github.com/devnishanthub)
- Blog: [nishant21.hashnode.dev](https://nishant21.hashnode.dev)
- X: [@lumenx21](https://x.com/lumenx21)
- LinkedIn: [nishantkumar-devops](https://www.linkedin.com/in/nishantkumar-devops/)

## Acknowledgments

- Thanks to the Go community for excellent documentation
- Redis for providing a fast and reliable database solution

---

Built with ❤️ while learning Go
```

