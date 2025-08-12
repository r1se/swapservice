# Base image for building the go project
FROM golang:latest AS build

# Switches to /tmp/app as the working directory, similar to 'cd'
WORKDIR /tmp/app

COPY . .

RUN go mod tidy
RUN go build -o ./out/swapservice ./cmd/standalone

#########################################################

# The project has been successfully built and we will use a lightweight alpine image to run the swapservice
FROM alpine:latest

# Adds CA Certificates to the image
RUN apk add ca-certificates

# Copies the binary file from the BUILD container to /app folder
COPY --from=build /tmp/app/out/swapservice /app/swapservice
COPY --from=build /tmp/app/configs/config.yml /etc/swapservice/config.yml

# Switches working directory to /app
WORKDIR "/app"

# Exposes the 3000 port from the container
ARG GRPC_HOST_PORT=10000
ARG HTTP_HOST_PORT=11000
EXPOSE $GRPC_HOST_PORT
EXPOSE $HTTP_HOST_PORT

# Runs the binary once the container starts
CMD ./swapservice
