package router

import "github.com/SALT-Indonesia/salt-pkg/httpmanager"

// RegisterBE2 is the isolated mount point reserved for BE-2 (wallet, validate, redeem).
func RegisterBE2(_ *httpmanager.Server, _ SharedDeps) {}
