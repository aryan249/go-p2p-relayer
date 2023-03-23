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
	assert.Equal(t, svc.selfID, sig.Signer)
	assert.NotEmpty(t, sig.Signature)
}

func TestService_HandleMatchedOrder_InvalidEmpty(t *testing.T) {
	svc, _ := newTestService(t)
	mo := &types.MatchedOrder{}

	err := svc.HandleMatchedOrder(context.Background(), mo)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "verification failed")
}

func TestService_HandleMatchedOrder_WrongSide(t *testing.T) {
	svc, _ := newTestService(t)
	mo := testutil.SampleMatchedOrder("match-1")
	mo.BuyOrder.Side = types.SideSell // wrong side

	err := svc.HandleMatchedOrder(context.Background(), mo)
	assert.Error(t, err)
}

func TestService_HandleMatchedOrder_PairMismatch(t *testing.T) {
	svc, _ := newTestService(t)
	mo := testutil.SampleMatchedOrder("match-1")
	mo.SellOrder.Pair = "BTC/USDC"

	err := svc.HandleMatchedOrder(context.Background(), mo)
	assert.Error(t, err)
}

func TestVerifyMatchedOrder_Valid(t *testing.T) {
	mo := testutil.SampleMatchedOrder("match-1")
	err := verifyMatchedOrder(mo)
	assert.NoError(t, err)
}

func TestVerifyMatchedOrder_EmptyID(t *testing.T) {
	mo := testutil.SampleMatchedOrder("")
	err := verifyMatchedOrder(mo)
	assert.Error(t, err)
}

func TestVerifyMatchedOrder_PriceTooLow(t *testing.T) {
	mo := testutil.SampleMatchedOrder("match-1")
	mo.BuyOrder.Price = big.NewInt(100)
	mo.SellOrder.Price = big.NewInt(200) // buy < sell

	err := verifyMatchedOrder(mo)
	assert.Error(t, err)
}
