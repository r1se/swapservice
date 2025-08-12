package app

import (
	"context"
	"crypto/tls"
	"fmt"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/cors"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health/grpc_health_v1"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"strings"
	"swapservice/insecure"
	"swapservice/internal/logger"
	swapservice "swapservice/protofile"
	"swapservice/third_party"
)

// StartGateway runs the gRPC-Gateway, dialling the provided address.
func StartGateway(dialAddr string, gatewayAddr string, log logger.Logger, store Store, messaging Messaging, dedupTTL time.Duration) error {
	// Create a client connection to the gRPC Server we just started.
	// This is where the gRPC-Gateway proxies the requests.
	conn, err := grpc.DialContext(
		context.Background(),
		dialAddr,
		grpc.WithTransportCredentials(credentials.NewClientTLSFromCert(insecure.CertPool, "")),
		grpc.WithBlock(),
	)
	if err != nil {
		return fmt.Errorf("failed to dial server: %w", err)
	}

	// Start gateway
	gwmux := runtime.NewServeMux()
	err = swapservice.RegisterSwapserviceHandler(context.Background(), gwmux, conn)
	if err != nil {
		return fmt.Errorf("failed to register gateway: %w", err)
	}
	oa := getOpenAPIHandler()

	// Start ws hub
	wsHub := NewHub(log, store, messaging, NewDeduplication(log, dedupTTL))
	go wsHub.Run()
	handlers := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if strings.HasPrefix(r.URL.Path, "/api") {
			gwmux.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/health") {
			runtime.NewServeMux(runtime.WithHealthEndpointAt(grpc_health_v1.NewHealthClient(conn), "/health"))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/metrics") {
			promhttp.Handler().ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/ws") {
			serveWs(wsHub, w, r)
			return
		}
		oa.ServeHTTP(w, r)
	})

	// Set cors for user
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowCredentials: true,
	})
	handlersWithCors := c.Handler(handlers)

	gwServer := &http.Server{Addr: gatewayAddr, Handler: handlersWithCors}
	if strings.ToLower(os.Getenv("SERVE_HTTPS")) == "true" {
		// #nosec G402
		gwServer.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{insecure.Cert},
		}
		log.Infof("Serving Gateway and OpenAPI Documentation on https://%v", gatewayAddr)
		log.Infof("Serving Websocket on wss://%v", gatewayAddr)
		return fmt.Errorf("serving gRPC-Gateway server: %w", gwServer.ListenAndServeTLS("", ""))
	}

	log.Infof("Serving Gateway and OpenAPI Documentation on http://%v", gatewayAddr)
	log.Infof("Serving WS on ws://%v/", gatewayAddr)
	return fmt.Errorf("serving gRPC-Gateway server: %w", gwServer.ListenAndServe())
}

// getOpenAPIHandler serves an OpenAPI UI.
func getOpenAPIHandler() http.Handler {
	_ = mime.AddExtensionType(".svg", "image/svg+xml")
	// Use subdirectory in embedded files

	subFS, err := fs.Sub(third_party.OpenAPI, "OpenAPI")
	if err != nil {
		panic("couldn't create sub filesystem: " + err.Error())
	}
	return http.FileServer(http.FS(subFS))
}
