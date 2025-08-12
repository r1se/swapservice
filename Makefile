install:
	go mod tidy
	go mod download google.golang.org/protobuf@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go get github.com/grpc-ecosystem/grpc-gateway/v2/internal/descriptor@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

generate:
	protoc  -I ./protofile \
				--go_out=./protofile \
				--go_opt=paths=source_relative \
				--go-grpc_out=require_unimplemented_servers=false:./protofile \
				--go-grpc_opt=paths=source_relative \
				--grpc-gateway_out=./protofile \
				--grpc-gateway_opt allow_delete_body=true \
				--grpc-gateway_opt logtostderr=true \
				--grpc-gateway_opt paths=source_relative \
				--grpc-gateway_opt generate_unbound_methods=true \
				--openapiv2_out=./third_party/OpenAPI \
				--openapiv2_opt allow_delete_body=true \
				--openapiv2_opt logtostderr=true \
				--openapiv2_opt generate_unbound_methods=true \
				--openapiv2_opt output_format=yaml	\
				 --experimental_allow_proto3_optional=true \
				./protofile/*.proto

clean:
	rm -f ./protofile/*.go
	rm -f ./third_party/OpenAPI/*.swagger.yaml



#ifeq ($(OS),Windows_NT)
#install:
#	go get github.com/grpc-ecosystem/grpc-gateway/v2/internal/descriptor@v2.20.0
#	go mod download google.golang.org/grpc/cmd/protoc-gen-go-grpc
#	go install \
#		google.golang.org/protobuf/cmd/protoc-gen-go \
#		google.golang.org/grpc/cmd/protoc-gen-go-grpc \
#		github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway \
#		github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2

#generate:
#	protoc  -I .\protofile \
#				--go_out=.\protofile \
#				--go_opt=paths=source_relative \
#				--go-grpc_out=require_unimplemented_servers=false:.\protofile \
#				--go-grpc_opt=paths=source_relative \
#				--grpc-gateway_out=.\protofile \
#				--grpc-gateway_opt allow_delete_body=true \
#				--grpc-gateway_opt logtostderr=true \
#				--grpc-gateway_opt paths=source_relative \
#				--grpc-gateway_opt generate_unbound_methods=true \
#				--openapiv2_out=.\third_party\OpenAPI \
#				--openapiv2_opt logtostderr=true \
#				--openapiv2_opt allow_delete_body=true
#				--openapiv2_opt generate_unbound_methods=true \
#				.\protofile\\*.proto

#clean:
#	del /S .\protofile\*.go
#	del /S .\third_party\OpenAPI\*.swagger.json
#endif
