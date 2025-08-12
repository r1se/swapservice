# swapservice

# Start
`docker build -t swapservice . && docker run -p 11000:11000 -it swapservice
`

# Work or test with Chrome:
Setup extension ``WebSocket King Client``

Connect to ``ws://0.0.0.0:11000/WS``

## API documentation

When server is running you can get docs via https://0.0.0.0:11000/

## Configuration file
By default, config file name is `config.yml` and is searched in `/usr/local/etc/` or `./configs` subfolder.

You can change the default config file by changing the `defaultConfigFilename` variable in `configs/constants.go`

## Contributing

#### NEED :
#### - Protocol Buffer compiler (https://grpc.io/docs/protoc-installation/)
#### - Golang 1.22 or GREATER (https://go.dev/doc/install)
#### - Make utils (https://www.gnu.org/software/make)

After cloning the repo, there are a couple of initial steps;

1. Install to generate dependencies with `make install`.
   This will install `protoc-gen-go`, `protoc-gen-go-grpc`, `protoc-gen-grpc-gateway` and
   `protoc-gen-openapiv2` which are necessary for us to generate the Go and swagger files.
2. Generate the files with `make generate`.
3. Run your app use command `go run ./cmd/standalone/main.go `

## Project struct

/cmd - cmd file for start application

/configs - configuration file for restApi params, DB, and etc

/insecure - tls cert

/internal - internal logic
- app - handler implementation from .proto file
- config - config parse implementation
- logger - logging implementation

/pkg - packages like storage, or message broker, etc.

/protofile - configuration your service and proto models/interfaces

/third_party - some external utils, such as embed Swagger and etc

More about golang struct see: https://github.com/golang-standards/project-layout/blob/master/README_ru.md

