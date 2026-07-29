#include <atomic>
#include <cstring>
#include <iostream>
#include <sstream>
#include <string>
#include <thread>
#include <vector>

#ifdef _WIN32
#define WIN32_LEAN_AND_MEAN
#include <winsock2.h>
#include <ws2tcpip.h>
using sock_t = SOCKET;
#pragma comment(lib, "ws2_32.lib")
#else
#include <arpa/inet.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <sys/types.h>
#include <unistd.h>
using sock_t = int;
#define INVALID_SOCKET (-1)
#define SOCKET_ERROR   (-1)
#endif

static void init_sockets() {
#ifdef _WIN32
  WSADATA wsaData;
  WSAStartup(MAKEWORD(2, 2), &wsaData);
#endif
}

static void cleanup_sockets() {
#ifdef _WIN32
  WSACleanup();
#endif
}

static void close_sock(sock_t s) {
#ifdef _WIN32
  closesocket(s);
#else
  close(s);
#endif
}

static bool send_all(sock_t s, const char* buf, size_t len) {
  size_t sent = 0;
  while (sent < len) {
#ifdef _WIN32
    int n = send(s, buf + sent, static_cast<int>(len - sent), 0);
#else
    ssize_t n = ::send(s, buf + sent, len - sent, 0);
#endif
    if (n <= 0) return false;
    sent += static_cast<size_t>(n);
  }
  return true;
}

static void handle_client(sock_t client) {
  std::string req;
  char buffer[4096];
  while (true) {
#ifdef _WIN32
    int n = recv(client, buffer, sizeof(buffer), 0);
#else
    ssize_t n = recv(client, buffer, sizeof(buffer), 0);
#endif
    if (n <= 0) break;
    req.append(buffer, buffer + n);
    if (req.find("\r\n\r\n") != std::string::npos) break;
    if (req.size() > 64 * 1024) break; // limit
  }

  // Very small HTTP/1.1 parser: request-line and headers split
  std::istringstream stream(req);
  std::string request_line;
  if (!std::getline(stream, request_line)) {
    close_sock(client);
    return;
  }
  if (!request_line.empty() && request_line.back() == '\r') request_line.pop_back();

  std::string method, path, version;
  {
    std::istringstream rl(request_line);
    rl >> method >> path >> version;
  }

  // Build a simple response body
  std::string body = "<html><body><h1>cpp_server</h1><p>path: " + path + "</p></body></html>\n";
  std::ostringstream resp;
  resp << "HTTP/1.1 200 OK\r\n";
  resp << "Content-Type: text/html; charset=utf-8\r\n";
  resp << "Content-Length: " << body.size() << "\r\n";
  resp << "Connection: close\r\n";
  resp << "\r\n";
  resp << body;

  std::string out = resp.str();
  send_all(client, out.data(), out.size());
  close_sock(client);
}

int main(int argc, char** argv) {
  init_sockets();

  int port = 8080;
  if (argc >= 2) {
    port = std::atoi(argv[1]);
  } else {
    const char* p = std::getenv("PORT");
    if (p) port = std::atoi(p);
  }

  sock_t server_sock = INVALID_SOCKET;
  server_sock = socket(AF_INET, SOCK_STREAM, 0);
  if (server_sock == INVALID_SOCKET) {
    std::cerr << "socket() failed\n";
    return 1;
  }

  int opt = 1;
  setsockopt(server_sock, SOL_SOCKET, SO_REUSEADDR,
             reinterpret_cast<const char*>(&opt), sizeof(opt));

  sockaddr_in addr{};
  addr.sin_family = AF_INET;
  addr.sin_addr.s_addr = INADDR_ANY;
  addr.sin_port = htons(static_cast<uint16_t>(port));

  if (bind(server_sock, reinterpret_cast<sockaddr*>(&addr), sizeof(addr)) == SOCKET_ERROR) {
    std::cerr << "bind() failed\n";
    close_sock(server_sock);
    cleanup_sockets();
    return 1;
  }

  if (listen(server_sock, 128) == SOCKET_ERROR) {
    std::cerr << "listen() failed\n";
    close_sock(server_sock);
    cleanup_sockets();
    return 1;
  }

  std::cout << "cpp_server listening on port " << port << "\n";

  std::atomic<bool> running{true};

  while (running) {
    sockaddr_in client_addr{};
#ifdef _WIN32
    int len = sizeof(client_addr);
#else
    socklen_t len = sizeof(client_addr);
#endif
    sock_t client = accept(server_sock, reinterpret_cast<sockaddr*>(&client_addr), &len);
    if (client == INVALID_SOCKET) continue;
    std::thread t(handle_client, client);
    t.detach();
  }

  close_sock(server_sock);
  cleanup_sockets();
  return 0;
}
