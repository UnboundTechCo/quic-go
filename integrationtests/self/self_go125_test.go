//go:build go1.25

package self_test

import (
	std_tls "crypto/tls"

	tls "github.com/Psiphon-Labs/psiphon-tls"
)

func getCurveID(connState tls.ConnectionState) std_tls.CurveID {
	return tls.UnsafeFromConnectionState(&connState).CurveID
}
