# REST API Gateway for a simple gRPC test server
This gateway is built on top of generated client/server/gateway interfaces from .proto files
in [proto-example](https://github.com/OleksUMD/proto-example) repository

## Prerequisites

### All the following tools should be installed before trying to run the grpc gateway
* [Go](https://go.dev/)
* [OpenSSL](https://github.com/openssl/openssl#build-and-install)
* [GNU make](https://github.com/mirror/make)

### Generate TLS certificates for the gateway-to-gRPC-server connection
* Clone the repository:
`$ git clone https://github.com/OleksUMD/grpc_rest_gateway.git`
* Go to the project's root directory:
`$ cd grpc_rest_gateway`
* Create directory `certs` in the root directory of the gateway project
> `$ mkdir certs`
* Copy `openssl.sh` script from the [server repository](https://github.com/OleksUMD/grpc_test_server)
to the root directory of the gateway project.
* Create .env file with corresponding variables(follow the instructions in the server repository)
* Run the script: `$ ./openssl.sh`


## Steps to run the project
> N.B. Tested only on Ubuntu 24.04 with Go 1.26.5
* Download and start the server from [this repository](https://github.com/OleksUMD/grpc_test_server):
* Go to the gateway project's root directory:
`$ cd grpc_rest_gateway`
* Run Makefile:
`$ make execute`

## Testing
Download "proto-example/protogen/gateway/openapiv2/merged.swagger.yaml" file from this [repo](https://github.com/OleksUMD/proto-example) and import it into any appropriate desktop client(Postman, Insomnia, Yaak etc.).
Use desktop API client to make REST api calls.
