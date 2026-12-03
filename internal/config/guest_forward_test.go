package config

import (
	"strings"
	"testing"
)

func TestGuestForwardValidation(t *testing.T) {
	for _, tc := range []struct {
		name, rules string
		valid       bool
	}{
		{"selected", `[{"address":"10.0.2.250","port":8088,"target":"127.0.0.1","targetPort":8080}]`, true},
		{"shell", `[{"address":"10.0.2.250","port":8088,"target":"127.0.0.1;id","targetPort":8080}]`, false},
		{"gateway", `[{"address":"10.0.2.2","port":8088,"target":"127.0.0.1","targetPort":8080}]`, false},
		{"outside", `[{"address":"192.168.1.2","port":8088,"target":"127.0.0.1","targetPort":8080}]`, false},
		{"zero-port", `[{"address":"10.0.2.250","port":0,"target":"127.0.0.1","targetPort":8080}]`, false},
		{"wildcard", `[{"address":"10.0.2.250","port":8088,"target":"0.0.0.0","targetPort":8080}]`, false},
		{"broadcast", `[{"address":"10.0.2.250","port":8088,"target":"255.255.255.255","targetPort":8080}]`, false},
		{"duplicate", `[{"address":"10.0.2.250","port":8088,"target":"127.0.0.1","targetPort":8080},{"address":"10.0.2.250","port":8088,"target":"127.0.0.2","targetPort":8081}]`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(`{"apiVersion":"v1alpha1","name":"demo","resources":{"cpu":1,"memoryMiB":512,"diskGiB":2},"media":{"iso":"install.iso"},"network":{"guestForwards":` + tc.rules + `}}`))
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
		})
	}
}
