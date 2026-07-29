# Technical Decisions

## Maven multi-module project

The project uses one root Maven build with two child modules: `server` and `loadbalancer`. This keeps the code in one repository while still separating the HTTP server from the load balancer. Each module can later build into its own runnable program.

## Separate server and load balancer modules

The HTTP server and load balancer are separate modules because they represent separate processes in the final architecture. A real load balancer runs in front of backend servers, accepts client traffic, and forwards it to server instances. Keeping them separate from the start makes that architecture visible in the code.

## Manual HTTP parsing

The server reads raw bytes from the socket and parses the HTTP request itself. That keeps the project focused on the protocol details frameworks normally hide: request lines, headers, bodies, and response formatting.

## Content-Length bodies only

The server supports request bodies using `Content-Length` only. Chunked transfer encoding is intentionally out of scope for this version.

## Connection close

Every server response includes `Connection: close`. That keeps each socket lifecycle simple: one request, one response, close.

## Java 21

The project targets Java 21 because it is a long-term support version and is already installed locally. It gives us a modern Java runtime while staying stable for a resume project.

## Round-robin load balancing

The load balancer uses round-robin because all backend servers are treated as equal. It is simple, stateless per request, and enough for the current architecture.

## AtomicInteger for backend selection

Multiple proxy workers can ask for the next backend at the same time. `AtomicInteger` makes the round-robin counter safe without using a larger synchronized block.

## CopyOnWriteArrayList for active backends

The active backend list is read often and changed rarely. `CopyOnWriteArrayList` keeps reads simple while health checks add or remove backends.

## Health checks

The load balancer checks `/health` on every backend at a fixed interval. Healthy backends are added to rotation, and failed backends are removed until they respond again.
