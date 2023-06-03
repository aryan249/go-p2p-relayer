package settlement

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

func TestSubmitter_SubmitWithoutDB(t *testing.T) {
	submitter := NewSubmitter(nil)

	mo := &types.MatchedOrder{
		ID: "match-1",
		BuyOrder: types.Order{
			ID:        "buy-1",
			Pair:      "ETH/USDC",
			Side:      types.SideBuy,
			Price:     big.NewInt(1000),
			Amount:    big.NewInt(10),
			CreatedAt: time.Now(),
		},
		SellOrder: types.Order{
			ID:        "sell-1",
			Pair:      "ETH/USDC",
			Side:      types.SideSell,
			Price:     big.NewInt(990),
			Amount:    big.NewInt(10),
			CreatedAt: time.Now(),
		},
		Price:     big.NewInt(995),
		Amount:    big.NewInt(10),
		MatchedAt: time.Now(),
	}

	sigs := []types.OrderSignature{
		{MatchID: "match-1", Signer: peer.ID("peer-1"), Signature: []byte("sig1")},
		{MatchID: "match-1", Signer: peer.ID("peer-2"), Signature: []byte("sig2")},
	}

	err := submitter.Submit(context.Background(), mo, sigs)
	require.NoError(t, err)
}

func TestSubmitter_SubmitNilMatch(t *testing.T) {
	submitter := NewSubmitter(nil)

	sigs := []types.OrderSignature{
		{MatchID: "match-1", Signer: peer.ID("peer-1"), Signature: []byte("sig1")},
	}

	err := submitter.Submit(context.Background(), nil, sigs)
	assert.NoError(t, err)
}

func TestNewSubmitter(t *testing.T) {
	s := NewSubmitter(nil)
	assert.NotNil(t, s)
	assert.Nil(t, s.settlements)
}
