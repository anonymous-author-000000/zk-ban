package zkban

import (
	"github.com/XXXX-1/zk-ban/circuit"
	"github.com/XXXX-1/zk-ban/primitives"
	"github.com/XXXX-1/zk-ban/snark"
	zkbanw "github.com/XXXX-1/zk-ban/witness"
	"github.com/consensys/gnark/backend/groth16"
)

type JoinRequest struct {
	UserPublicKey *zkbanw.UserPublicKey `json:"user_public_key"`
	Proof         groth16.Proof         `json:"proof"`
}

func RequestJoin(period int64, snarkProver *snark.SnarkProver) (*JoinRequest, *zkbanw.UserSecretKey, error) {
	u := primitives.RandBigInt()

	usk := zkbanw.UserSecretKey{
		Number: u,
	}

	upk, err := usk.PublicKey(period)
	if err != nil {
		return nil, nil, err
	}

	wit, err := circuit.NewJoinRequestWitness(period, upk, &usk)
	if err != nil {
		return nil, nil, err
	}

	proof, err := groth16.Prove(snarkProver.ConstraintSystem, snarkProver.ProveKey, wit)
	if err != nil {
		return nil, nil, err
	}

	return &JoinRequest{UserPublicKey: upk, Proof: proof}, &usk, nil
}

func (req *JoinRequest) Verify(period int64, verifyKey groth16.VerifyingKey) error {
	wit, err := circuit.NewPublicJoinRequestWitness(period, req.UserPublicKey)
	if err != nil {
		return err
	}

	pubWit, err := wit.Public()
	if err != nil {
		return err
	}

	err = groth16.Verify(req.Proof, verifyKey, pubWit)
	return err
}
