cmake_minimum_required(VERSION 3.10)
project(cpp_server LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

add_executable(cpp_server src/server.cpp)

if(WIN32)
  target_link_libraries(cpp_server PRIVATE ws2_32)
endif()
