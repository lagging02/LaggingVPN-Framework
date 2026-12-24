package main

import "laggingvpn/core"

func bundledProfiles() []core.ServerProfile {
	// Framework/public builds contain no configured or placeholder nodes.
	return []core.ServerProfile{}
}
