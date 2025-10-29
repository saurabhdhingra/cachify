# Caching HTTP Reverse Proxy (CLI Tool)

The Caching Proxy is a Command Line Interface (CLI) tool built in Go that acts as a middleware server. It forwards HTTP requests to a specified origin server, caches successful responses in memory, and serves cached data for repeated requests.

This tool is designed to demonstrate concurrent-safe in-memory caching and custom request/response handling using Go's net/http/httputil.ReverseProxy.

## Features

- **Reverse Proxy**: Forwards requests to a configurable origin URL.

- **Request Caching**: Caches successful GET requests in a concurrent-safe in-memory store.

- **Cache Headers**: Adds an X-Cache header to responses to clearly indicate the source:

    - X-Cache: HIT (Response served from memory cache)

    - X-Cache: MISS (Response fetched from origin server and saved to cache)

    - X-Cache: PASS (Request method was not GET, bypassing cache logic)

- **Cache Management**: Provides a CLI command to clear the cache without restarting the server.

## Prerequisites & Setup

1. **Go**: Go version 1.22 or later.

### Build the CLI Tool

From the project root directory, run the build command to create the executable:

```
go build -o caching-proxy cmd/caching-proxy/main.go
```

## Usage

The tool supports two primary commands: starting the server and clearing the cache.

### 1. Start the Server

You must provide both the --port for the proxy and the --origin URL for the backend server.

```
./caching-proxy --port <number> --origin <url>
```

**Example (Proxying to DummyJSON API)**:
(Note: It is crucial to use https:// for the origin if the backend redirects, as is common with public APIs like dummyjson.com.)

```
./caching-proxy --port 3000 --origin [https://dummyjson.com](https://dummyjson.com)
```

### 2. Clear the Cache

This command clears the entire in-memory cache and then exits.

```
./caching-proxy --clear-cache
```

## Testing & Verification

Once the server is running (e.g., on port 3000, pointing to https://dummyjson.com), you can test the caching behavior using curl.

### Test Cache MISS (First Call)

The first request must go to the origin server, resulting in a cache miss.

```
# Fetching product 1
curl -I http://localhost:3000/products/1
```

### Expected Headers:

```
HTTP/1.1 200 OK
X-Cache: MISS
```

### Test Cache HIT (Repeated Call)

The second request to the exact same URL should be served immediately from the local cache.

```
# Fetching product 1 again
curl -I http://localhost:3000/products/1
```

Expected Headers:

```
HTTP/1.1 200 OK
X-Cache: HIT
```

### Test Cache PASS (Non-GET Method)

Any non-GET request will bypass the cache entirely and receive the PASS status.

```
# Sending a POST request
curl -I -X POST http://localhost:3000/products/add
```

Expected Headers:

```
HTTP/1.1 200 OK
X-Cache: PASS
```

## Core Caching Logic Explained

The caching mechanism is implemented within the internal/proxy/proxy.go file, handling three distinct scenarios:

### 1. Request Handling (ServeHTTP method)

The ServeHTTP function acts as the entry point and applies the caching rules:

- **Method Check**: Requests using methods other than GET (e.g., POST, PUT, DELETE) are instantly forwarded to the origin and receive the X-Cache: PASS header, ensuring they bypass caching entirely.

- **Cache Lookup**: For GET requests, a unique cache key (method + full request URL) is generated. The proxy checks the concurrent-safe in-memory map.

- **HIT**: If data is found, the response is served directly via writeCachedResponse with X-Cache: HIT.

- **MISS**: If not found, X-Cache: MISS is set, and the request proceeds to the origin server.

### 2. Intercepting and Caching (handleProxyResponse hook)

This critical function is executed after the request returns from the origin server but before the response is sent back to the client.

1. **Header Sanitization**: It immediately calls resp.Header.Del("X-Cache") to remove any proxy/caching headers potentially sent by the origin's CDN (like Cloudflare). This ensures the client only sees the status provided by our proxy.

2. **Status Check**: It only processes and caches responses with successful status codes (200 to 299).

3. **Body Management**: Since the Go ReverseProxy consumes the response body during transmission, we must manually intervene:

    - The entire response body is read (io.ReadAll(resp.Body)) and stored in a buffer.

    - The original response body is closed.

    - The captured body and headers are saved to the Cache store.

    - Crucially, a new response body reader (io.NopCloser(bytes.NewReader(bodyBytes))) is created from the cached bytes and assigned back to resp.Body. This allows the ReverseProxy to successfully send the response content to the requesting client.

### 3. Serving Cached Data (writeCachedResponse method)

When a cache hit occurs, this function reconstructs the HTTP response using the cached Headers, Body, and StatusCode. It takes care to copy all necessary headers while omitting specific connection headers (Content-Length, Connection) which are managed by the Go HTTP server during the final write.

## Acknowledgement
https://roadmap.sh/projects/caching-server