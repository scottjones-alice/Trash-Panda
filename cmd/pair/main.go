// Pair is a single-use foreground sender. The desktop never listens by default.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/scottjones-alice/Trash-Panda/internal/panda"
	qr "github.com/skip2/go-qrcode"
	"golang.org/x/crypto/nacl/secretbox"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

var b64 = base64.StdEncoding

type session struct {
	key    [32]byte
	friend panda.Companion
	used   atomic.Bool
	done   chan struct{}
}
type snapshot struct {
	Version   int
	Challenge string
	Friend    panda.Companion
}

func (s *session) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || r.URL.Path != "/v1/pull" {
		http.NotFound(w, r)
		return
	}
	body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 256))
	packet, err := b64.DecodeString(string(body))
	if e != nil || err != nil || len(packet) != 24+16+4 {
		http.Error(w, "invalid", 400)
		return
	}
	n := [24]byte(packet)
	plain, ok := secretbox.Open(nil, packet[24:], &n, &s.key)
	if !ok || string(plain) != "pull" || !s.used.CompareAndSwap(false, true) {
		http.Error(w, "denied", 403)
		return
	}
	defer close(s.done)
	data, _ := json.Marshal(snapshot{1, b64.EncodeToString(n[:]), s.friend})
	var out [24]byte
	rand.Read(out[:])
	fmt.Fprint(w, b64.EncodeToString(secretbox.Seal(out[:], data, &out, &s.key)))
}
func main() {
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		fmt.Println("Missing LOCALAPPDATA")
		return
	}
	path := filepath.Join(dir, "TrashPanda", "profile.json")
	if _, err := os.Stat(path); err != nil {
		fmt.Println("Launch Trash Panda first.")
		return
	}
	p, err := panda.Load(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	addrs, _ := net.InterfaceAddrs()
	var ip string
	for _, a := range addrs {
		v, _, _ := net.ParseCIDR(a.String())
		if v.To4() != nil && v.IsPrivate() {
			fmt.Println("Available:", v)
			if ip == "" {
				ip = v.String()
			}
		}
	}
	if len(os.Args) > 1 {
		ip = os.Args[1]
	}
	if v := net.ParseIP(ip); v.To4() == nil || !v.IsPrivate() {
		fmt.Println("Specify a local private IPv4 address.")
		return
	}
	l, e := net.Listen("tcp4", net.JoinHostPort(ip, "47632"))
	if e != nil {
		fmt.Println(e)
		return
	}
	s := session{friend: p.Friend, done: make(chan struct{})}
	rand.Read(s.key[:])
	token := "tp1:" + ip + ":" + b64.EncodeToString(s.key[:])
	code, _ := qr.New(token, qr.Medium)
	fmt.Println("Scan in Trash Panda within two minutes. Keep this code private.")
	fmt.Println(code.ToSmallString(true))
	fmt.Println(token)
	server := http.Server{Handler: &s, ReadTimeout: 4 * time.Second, WriteTimeout: 4 * time.Second, MaxHeaderBytes: 4096}
	errCh := make(chan error, 1)
	go func() { errCh <- server.Serve(l) }()
	select {
	case <-s.done:
		fmt.Println("Snapshot served.")
	case <-time.After(120 * time.Second):
		fmt.Println("Expired.")
	case err := <-errCh:
		fmt.Println(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(ctx)
}
