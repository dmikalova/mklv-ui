package lazylink_test

import (
	"encoding/base64"
	"testing"

	"github.com/dmikalova/mklv-ui/lazylink"
)

func TestAttrs(t *testing.T) {
	const url = "/?q=house%3Amars+and+set%3Awoe"

	a := lazylink.Attrs(url)
	if _, ok := a["href"]; ok {
		t.Error("a lazy link has an href")
	}

	if a["tabindex"] != "0" {
		t.Errorf("tabindex %v, want 0", a["tabindex"])
	}

	enc, _ := a[lazylink.Attr].(string)

	got, err := base64.StdEncoding.DecodeString(enc)
	if err != nil || string(got) != url {
		t.Errorf("decoded %q, %v, want %q", got, err, url)
	}
}
