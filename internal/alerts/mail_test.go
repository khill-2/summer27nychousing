package alerts

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestExtract(t *testing.T) {
	msg := "Content-Type: multipart/alternative; boundary=x\r\n\r\n--x\r\nContent-Type: text/plain\r\n\r\n" +
		"https://airbnb.com/rooms/42?tracking=secret https://airbnb.com.evil.example/rooms/1\r\n" +
		"--x\r\nContent-Type: text/html\r\nContent-Transfer-Encoding: base64\r\n\r\n" +
		base64.StdEncoding.EncodeToString([]byte(`<a href="https://airbnb.com/rooms/42">1</a><a href="https://streeteasy.com/building/foo/1">2</a>`)) + "\r\n--x--\r\n"
	links, err := Extract(strings.NewReader(msg))
	if err != nil || strings.Join(links, " ") != "https://airbnb.com/rooms/42 https://streeteasy.com/building/foo/1" {
		t.Fatal(links, err)
	}
}
