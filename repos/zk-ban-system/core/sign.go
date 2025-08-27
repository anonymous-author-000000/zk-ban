package core

import (
	zkban "github.com/XXXX-1/zk-ban"
)

type Signature struct {
	Signature *zkban.Signature
	Message   []byte
}
