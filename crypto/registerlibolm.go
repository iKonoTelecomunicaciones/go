//go:build libolm

package crypto

import "github.com/iKonoTelecomunicaciones/go/crypto/libolm"

func init() {
	libolm.Register()
}
