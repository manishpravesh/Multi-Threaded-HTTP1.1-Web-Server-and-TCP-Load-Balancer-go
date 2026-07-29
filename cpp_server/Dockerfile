FROM ubuntu:22.04 AS build
RUN apt-get update && apt-get install -y build-essential cmake git && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY . /src
RUN mkdir build && cd build && cmake .. && cmake --build . --config Release

FROM ubuntu:22.04
RUN apt-get update && apt-get install -y libstdc++6 && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /src/build/cpp_server /app/cpp_server
EXPOSE 8080
CMD ["/app/cpp_server"]
