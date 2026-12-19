//go:build integration

// Outils communs aux tests d'intégration « boîte noire » de ce service.
//
// TestMain compile le vrai binaire du service (go build) une seule fois.
// Chaque test démarre ensuite ce binaire comme un vrai processus, configuré
// par ses variables d'environnement (PORT, adresses des services
// dépendants...), exactement comme dans un conteneur ou un pod Kubernetes,
// puis l'appelle par le réseau.
//
// Ce package est séparé du code du service (package main) : il n'utilise que
// les définitions gRPC générées (genproto), comme un vrai client.
//
// Exécution (depuis la racine du service) :
//   go test -tags=integration -count=1 -v ./test/integration/

package integration

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	// serviceDir : racine du service (deux niveaux au-dessus de test/integration).
	serviceDir string
	// serviceBin : chemin du binaire compilé par TestMain.
	serviceBin string
)

func TestMain(m *testing.M) {
	var err error
	if serviceDir, err = filepath.Abs(filepath.Join("..", "..")); err != nil {
		fmt.Fprintf(os.Stderr, "racine du service introuvable : %v\n", err)
		os.Exit(1)
	}

	binDir, err := os.MkdirTemp("", "integration-bin-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "dossier temporaire impossible : %v\n", err)
		os.Exit(1)
	}
	serviceBin = filepath.Join(binDir, "service")

	build := exec.Command("go", "build", "-o", serviceBin, ".")
	build.Dir = serviceDir
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "compilation du service impossible : %v\n", err)
		os.RemoveAll(binDir)
		os.Exit(1)
	}

	code := m.Run()
	os.RemoveAll(binDir)
	os.Exit(code)
}

// freePort demande au système un port TCP libre.
func freePort(t *testing.T) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("aucun port libre : %v", err)
	}
	defer lis.Close()
	return fmt.Sprint(lis.Addr().(*net.TCPAddr).Port)
}

// startService lance le binaire du service avec les variables d'environnement
// données, attend qu'il accepte les connexions et renvoie son adresse.
// Le processus est arrêté à la fin du test. En cas d'échec, ses journaux
// sont affichés pour faciliter le diagnostic.
func startService(t *testing.T, env map[string]string) string {
	t.Helper()

	port := freePort(t)
	addr := "127.0.0.1:" + port

	logPath := filepath.Join(t.TempDir(), "service.log")
	logFile, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("fichier de journal impossible : %v", err)
	}

	cmd := exec.Command(serviceBin)
	cmd.Dir = serviceDir // fichiers lus en relatif (catalogue, templates...)
	cmd.Env = append(os.Environ(), "PORT="+port)
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	cmd.Stdout, cmd.Stderr = logFile, logFile

	if err := cmd.Start(); err != nil {
		logFile.Close()
		t.Fatalf("démarrage du service impossible : %v", err)
	}

	exited := make(chan struct{})
	var waitErr error
	go func() {
		waitErr = cmd.Wait()
		logFile.Close()
		close(exited)
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-exited
	})

	logs := func() string {
		b, _ := os.ReadFile(logPath)
		return strings.TrimSpace(string(b))
	}

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-exited:
			t.Fatalf("le service s'est arrêté au démarrage (%v). Journaux :\n%s", waitErr, logs())
		default:
		}
		if conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond); err == nil {
			conn.Close()
			return addr
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("le service n'écoute toujours pas sur %s après 30 s. Journaux :\n%s", addr, logs())
	return ""
}

// startFakeGRPCServer démarre, dans le processus de test, un serveur gRPC
// sur un vrai port TCP (il remplace un service dépendant) et renvoie son
// adresse, à transmettre au service par variable d'environnement.
func startFakeGRPCServer(t *testing.T, register func(*grpc.Server)) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("aucun port libre : %v", err)
	}
	srv := grpc.NewServer()
	register(srv)
	go srv.Serve(lis)
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

// dial ouvre une connexion cliente gRPC vers le service testé.
func dial(t *testing.T, addr string) *grpc.ClientConn {
	t.Helper()
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("connexion gRPC impossible : %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}
