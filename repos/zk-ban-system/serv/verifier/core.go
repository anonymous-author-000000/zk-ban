package verifier

import (
	coreverifier "github.com/XXXX-1/zk-ban-system/core/verifier"
)

type VerifierServer struct {
	Verifier *coreverifier.Verifier
}

func NewVerifierServer(verifier *coreverifier.Verifier) *VerifierServer {
	return &VerifierServer{
		Verifier: verifier,
	}
}
