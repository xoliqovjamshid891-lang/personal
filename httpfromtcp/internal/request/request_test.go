package request

import (
	"strings"
	"testing"
)

func Test_Request_From_Reader_Odiy(t *testing.T) {
	input := "GET /coffee HTTP/1.1\r\n"

	rl, err := RequestFromReader(strings.NewReader(input))
	if err != nil {
		t.Fatalf("xato kutilmagandi lekin keldi %s", err)
	}
	if rl.RequestLine.Method != "GET" {
		t.Fatalf("biza %s kutayotgandik %q emas", "GET", rl.RequestLine.Method)
	}
	if rl.RequestLine.RequestTarget != "coffee" {
		t.Fatalf("biza kutgan edik %s keldi %q", "cofee", rl.RequestLine.RequestTarget)
	}
	if rl.RequestLine.HttpVersion != "HTTP/1.1" {
		t.Fatalf("biz bunaqa kutgan edik %s keldi %q", "HTTP/1.1", rl.RequestLine.HttpVersion)
	}
}
