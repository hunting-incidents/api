package main

//go:generate go run github.com/ogen-go/ogen/cmd/ogen -target ./router/server -package server -clean -config .ogen.yml ./spec/openapi/openapi.yaml
//go:generate go run github.com/sqlc-dev/sqlc/cmd/sqlc generate
