package validator

import (
	"context"
	"crypto/rand"
	"math/big"
	"testing"

	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
	"github.com/aryansoni/go-p2p-relayer/testutil"
)

func newTestService(t *testing.T) (*Service, chan *types.OrderSignature) {
	t.Helper()
	privKey, _, err := crypto.GenerateEd25519Key(rand.Reader)
	require.NoError(t, err)
	pubKey := privKey.GetPublic()
	peerID, err := peer.IDFromPublicKey(pubKey)
	require.NoError(t, err)
	sigCh := make(chan *types.OrderSignature, 10)
	svc := NewService(peerID, privKey, sigCh)
	return svc, sigCh
}

func TestService_HandleMatchedOrder_Valid(t *testing.T) {
	svc, sigCh := newTestService(t)
	mo := testutil.SampleMatchedOrder("match-1")
	err := svc.HandleMatchedOrder(context.Background(), mo)
	require.NoError(t, err)
	sig := <-sigCh
	assert.Equal(t, "match-1", sig.MatchID)
	assert.NotEmpty(t, sig.Signature)
}
