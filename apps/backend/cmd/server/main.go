package main

import (
	"flag"
	"log"

	"assessment/backend/internal/config"
	"assessment/backend/internal/crypto"
	"assessment/backend/internal/database"
	"assessment/backend/internal/router"
)

// @title						Assessment Backend API
// @version					1.0
// @description				Backend REST API service documentation.
// @BasePath					/api
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Format: Bearer <token>
func main() {
	env := flag.String("env", "development", "Environment aplikasi (development, staging, production)")
	flag.Parse()


	cfg, err := config.Load(*env)
	if err != nil {
		log.Fatalf("Gagal memuat konfigurasi: %v", err)
	}

	
	pool, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Kunci enkripsi kolom jawaban (AES-256-GCM).
	cipher, err := crypto.New(cfg.EncryptionKey)
	if err != nil {
		log.Fatalf("kunci enkripsi tidak valid: %v", err)
	}
	if cfg.EncryptionKeyFallback {
		log.Println("PERINGATAN: BE_ENCRYPTION_KEY tidak diisi, memakai kunci dev yang TIDAK aman")
	}

	r := router.New(cfg, pool, cipher)
	
	log.Printf("Aplikasi berjalan di mode: %s pada port %s\n", cfg.Env, cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
