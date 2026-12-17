package main

import (
	"golang.org/x/crypto/nacl/secretbox"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestOneUse(t *testing.T) {
	s := session{done: make(chan struct{})}
	var n [24]byte
	req := func(body []byte) int {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("POST", "/v1/pull", strings.NewReader(b64.EncodeToString(body))))
		return w.Code
	}
	packet := secretbox.Seal(n[:], []byte("pull"), &n, &s.key)
	packet[27] ^= 1
	if req(packet) != 403 {
		t.Fatal("tampering")
	}
	packet[27] ^= 1
	if req(packet) != 200 || req(packet) != 403 {
		t.Fatal("single use")
	}
}

func TestMobile(t *testing.T) {
	if os.Getenv("PANDA_INTEROP") != "1" {
		t.Skip("needs mobile dependencies")
	}
	s := session{done: make(chan struct{})}
	s.friend.ID = strings.Repeat("a", 32)
	s.friend.Name = "Pip"
	srv := httptest.NewServer(&s)
	defer srv.Close()
	cmd := exec.Command("node", "--test", "../../mobile/test.cjs")
	cmd.Env = append(os.Environ(), "TEST_PAIR=tp1:10.0.0.1:"+b64.EncodeToString(s.key[:]), "TEST_URL="+srv.URL)
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatal(string(b), e)
	}
}
