package seed

import (
	"github.com/google/uuid"
)

var ns = uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

func demoID(key string) string {
	return uuid.NewSHA1(ns, []byte("addyatra-demo:"+key)).String()
}
