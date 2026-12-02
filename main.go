package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"microsus/controller"
	"microsus/model"
	"microsus/server"
)

func main() {
	addr := ":8080"

	fila := model.NovoFila()

	authMgr := model.NewManager(model.DefaultUsuario, model.DefaultSenha)

	router := controller.NewRouter(fila, authMgr)

	srv := server.NewTCPServer(addr, router)

	_, err := srv.Start()
	if err != nil {
		log.Fatalf("falha ao iniciar socket TCP em %s: %v", addr, err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println("\nEncerrando servidor MicroSUS...")
		_ = srv.Close()
	}()

	fmt.Printf("MicroSUS ouvindo em http://localhost%s\n", addr)
	fmt.Printf("Login: POST /login  usuario=%q  senha=%q\n", model.DefaultUsuario, model.DefaultSenha)
	fmt.Println("Pressione Ctrl+C para encerrar.")

	if err := srv.Serve(); err != nil {
		log.Fatalf("erro no servidor TCP: %v", err)
	}
}
