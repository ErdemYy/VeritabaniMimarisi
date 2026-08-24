package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"bitcask-engine/engine"
	pb "bitcask-engine/proto"
	"bitcask-engine/server"

	"google.golang.org/grpc"
)

func main() {
	// 1. Initialize the storage engine in the ./data directory
	dbDir := "./data"
	db, err := engine.Open(dbDir)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Printf("Bitcask Database initialized successfully at %s", dbDir)

	// 2. Initialize the gRPC server network listener
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen on port 50051: %v", err)
	}

	grpcServer := grpc.NewServer()
	dbServer := server.NewGRPCServer(db)
	
	// Register the interface
	pb.RegisterDatabaseServiceServer(grpcServer, dbServer)

	// 3. Start the gRPC server asynchronously
	go func() {
		log.Println("Starting gRPC server on :50051...")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// 4. Graceful Shutdown listener capturing SIGINT and SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Block until a signal is received
	<-quit
	log.Println("Shutdown signal received, initiating graceful shutdown...")

	// Safely stop taking new gRPC connections and wait for pending RPCs to finish
	grpcServer.GracefulStop()
	log.Println("gRPC server gracefully stopped.")

	// Safely close the append-only data file
	if err := db.Close(); err != nil {
		log.Printf("Error during database shutdown: %v", err)
	} else {
		log.Println("Database closed successfully.")
	}

	log.Println("Shutdown sequence complete. Goodbye!")
}
