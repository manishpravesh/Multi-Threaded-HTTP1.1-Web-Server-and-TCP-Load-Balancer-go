# Multi-Threaded HTTP/1.1 Web Server and TCP Load Balancer

Raw HTTP/1.1 web server and TCP load balancer in Java.

## Completed Phases

1. Maven multi-module project skeleton.
2. Raw HTTP server with manual HTTP/1.1 parsing.
3. Fixed thread pool request handling.
4. TCP load balancer with round-robin routing and health checks.
5. Docker Compose setup and project documentation.

## Project Structure

```text
.
|-- pom.xml
|-- docker-compose.yml
|-- server
|   |-- pom.xml
|   |-- Dockerfile
|   `-- src/main/java/com/akani/server/ServerMain.java
|-- loadbalancer
|   |-- backends.json
|   |-- Dockerfile
|   |-- pom.xml
|   `-- src/main/java/com/akani/loadbalancer/LoadBalancerMain.java
|-- README.md
`-- DECISIONS.md
```

## Modules

- `server`: raw HTTP/1.1 web server using `ServerSocket`, manual parsing, and a fixed worker pool.
- `loadbalancer`: TCP reverse proxy using round-robin routing and active health checks.
- `cpp_server`: minimal hand-rolled HTTP/1.1 server in C++ (plain sockets, simple parser).

## Build

```powershell
mvn clean package
```

### Build C++ server (optional)

Linux/macOS:

```bash
mkdir -p cpp_server/build && cd cpp_server/build
cmake ..
cmake --build .
./cpp_server 8081
```

Windows (PowerShell, Visual Studio / MSVC):

```powershell
mkdir cpp_server\build; cd cpp_server\build
cmake ..
cmake --build . --config Release
.\Release\cpp_server.exe 8081
```

## Run Locally

Start three backend servers:

```powershell
# Java backends (existing Java server)
java -jar server/target/server-1.0-SNAPSHOT.jar --port 8081
java -jar server/target/server-1.0-SNAPSHOT.jar --port 8082
java -jar server/target/server-1.0-SNAPSHOT.jar --port 8083

# OR: run the C++ backends (from `cpp_server`)
mkdir -p cpp_server/build && cd cpp_server/build && cmake .. && cmake --build .
./cpp_server 8081 &
./cpp_server 8082 &
./cpp_server 8083 &
```

Start the load balancer:

```powershell
java -jar loadbalancer/target/loadbalancer-1.0-SNAPSHOT.jar --port 8080
```

The load balancer defaults to local backends on ports `8081`, `8082`, and `8083`.

## Test

```powershell
curl http://localhost:8081/
curl http://localhost:8081/health
curl -X POST -d "{\"test\":1}" http://localhost:8081/echo
curl http://localhost:8080/health
```

## Run With Docker

```powershell
docker compose up --build
```

Then test through the load balancer:

```powershell
curl http://localhost:8080/health
```
