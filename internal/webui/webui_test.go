package webui

import (
	"io"
	"testing"
)

func TestFSServesIndex(t *testing.T) {
	static, err := FS()
	if err != nil {
		t.Fatal(err)
	}
	f, err := static.Open("index.html")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(f)
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if len(body) == 0 {
		t.Fatal("empty index")
	}
}
