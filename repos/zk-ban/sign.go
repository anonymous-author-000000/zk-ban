package zkban

import (
	"github.com/XXXX-1/zk-ban/circuit"
	"github.com/XXXX-1/zk-ban/primitives"
	"github.com/XXXX-1/zk-ban/snark"
	zkbanw "github.com/XXXX-1/zk-ban/witness"
	"github.com/consensys/gnark/backend/groth16"
)

type Signature struct {
	Commit *zkbanw.SignCommit
	Proof  groth16.Proof
}

func Sign(m *primitives.BigInt, counter int64, signer *zkbanw.Signer, gpk *zkbanw.GroupPublicKey, prover *snark.SnarkProver) (*Signature, error) {
	sessionTag := signer.SessionTag(counter)
	r := primitives.RandBigInt()

	comm, err := signer.CommitSign(m, r, sessionTag)
	if err != nil {
		return nil, err
	}

	wit, err := circuit.NewSignWitness(m, r, counter, comm, signer, gpk)
	if err != nil {
		return nil, err
	}

	proof, err := groth16.Prove(prover.ConstraintSystem, prover.ProveKey, wit)
	if err != nil {
		return nil, err
	}

	signature := Signature{
		Commit: comm,
		Proof:  proof,
	}
	return &signature, nil
}

func (signature *Signature) Verify(m *primitives.BigInt, period int64, gpk *zkbanw.GroupPublicKey, verifyKey groth16.VerifyingKey) error {
	pubWit, err := circuit.NewPublicSignWitness(m, 0, signature.Commit, period, gpk)
	if err != nil {
		return err
	}

	err = groth16.Verify(signature.Proof, verifyKey, pubWit)
	return err
}
