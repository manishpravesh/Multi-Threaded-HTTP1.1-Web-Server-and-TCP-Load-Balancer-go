# cpp_server

Minimal hand-rolled HTTP/1.1 server in C++ (no frameworks).

Build (Linux/macOS):

```bash
mkdir build && cd build
cmake ..
cmake --build .
./cpp_server 8080
```

Build (Windows, PowerShell):

```powershell
mkdir build; cd build
cmake ..
cmake --build . --config Release
.\Release\cpp_server.exe 8080
```

Notes:
- Simple, hand-written parsing of the request line and headers (stops at the first blank line).
- Uses plain BSD sockets / Winsock and `std::thread` for concurrency.
- Intended as a minimal example to demonstrate "hand-rolled TCP socket handling and HTTP/1.1 parser from scratch in C++".
