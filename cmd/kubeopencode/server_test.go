// Copyright Contributors to the KubeOpenCode project

package main

import "testing"

// Anonymous access must be opt-in: the Helm chart's allowAnonymous=false
// relies on this default when an older chart omits the flag.
func TestServerAuthAllowAnonymousDefaultsOff(t *testing.T) {
	f := serverCmd.Flags().Lookup("auth-allow-anonymous")
	if f == nil {
		t.Fatal("flag --auth-allow-anonymous not registered")
	}
	if f.DefValue != "false" {
		t.Errorf("--auth-allow-anonymous default = %q, want %q", f.DefValue, "false")
	}
}
