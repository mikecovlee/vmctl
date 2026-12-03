package docker

import (
	"strings"
	"testing"

	"vmctl/internal/config"
)

func TestGuestForwardKeepsRestrictedNetwork(t *testing.T) {
	s := config.Spec{Network: config.Network{Mode: "isolated", GuestForwards: []config.GuestForward{{Address: "10.0.2.250", Port: 8088, Target: "127.0.0.1", TargetPort: 8080}}}}
	args := QEMUArgs(s, "52:54:00:00:00:01", false)
	for i, arg := range args {
		if arg == "-netdev" {
			if args[i+1] != "user,id=net0,ipv6=off,restrict=on,guestfwd=tcp:10.0.2.250:8088-cmd:socat - TCP4:127.0.0.1:8080" {
				t.Fatalf("unexpected network: %s", args[i+1])
			}
			return
		}
	}
	t.Fatal("missing network", strings.Join(args, " "))
}
