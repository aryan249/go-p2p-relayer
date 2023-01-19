package settlement

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

type Submitter struct{}

func NewSubmitter() *Submitter {
	return &Submitter{}
}

func (s *Submitter) Submit(ctx context.Context, match *types.MatchedOrder, sigs []types.OrderSignature) error {
	id := fmt.Sprintf("settlement-%s", uuid.New().String())
	log.WithFields(log.Fields{"settlement_id": id, "signatures": len(sigs)}).Info("settlement submitted")
	return nil
}
