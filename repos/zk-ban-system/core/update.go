package core

import zkban "github.com/XXXX-1/zk-ban"

type UpdateRequest struct {
	Before        int64
	UpdateRequest *zkban.UpdateRequest
}
