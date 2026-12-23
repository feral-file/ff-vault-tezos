package tezos

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ed25519hd "github.com/feral-file/go-ed25519-hd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type wallet struct {
	seed       string
	account    string
	rpcURL     string
	network    string
	index      uint
	derivePath string
	chainID    string
}

const (
	mainnetChainID = "NetXdQprcVkpaWU"
	testnetChainID = "NetXnHfVqm9iesp"
)

// fakeNode answers the RPC calls NewWallet makes, so the tests need no public node.
func fakeNode(t *testing.T, chainID string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/chain_id"):
			fmt.Fprintf(w, "%q", chainID)
		case strings.HasSuffix(r.URL.Path, "/metadata"):
			fmt.Fprint(w, `{"protocol":"PtParisBxoLz5gzMmn3d9WBQNoPSZakgnkMC2VNuQ3KXfUtUQeZ"}`)
		case strings.HasSuffix(r.URL.Path, "/constants"):
			fmt.Fprint(w, "{}")
		case strings.HasSuffix(r.URL.Path, "/version"):
			fmt.Fprint(w, `{"network_version":{"chain_name":"TEZOS"}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func fakeBrokenNode(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestNewWallet(t *testing.T) {
	for _, w := range testWallet(t) {
		s, _ := hex.DecodeString(w.seed)
		nw, err := NewWallet(s, w.network, w.rpcURL)
		require.NoError(t, err)
		assert.EqualValues(t, w.account, nw.Account())
		assert.EqualValues(t, nw.rpcClient, nw.RPCClient())
		assert.EqualValues(t, w.chainID, nw.ChainID())
	}

	for _, ww := range testWrongNetworkWallet(t) {
		s, _ := hex.DecodeString(ww.seed)
		_, err := NewWallet(s, ww.network, ww.rpcURL)
		assert.EqualError(t, err, ErrWrongChainID.Error())
	}

	for _, ww := range testWrongSeedSizeWallet(t) {
		s, _ := hex.DecodeString(ww.seed)
		_, err := NewWallet(s, ww.network, ww.rpcURL)
		assert.EqualError(t, err, ed25519hd.ErrWrongSeedSize.Error())
	}

	for _, ww := range testWrongRpcNodeWallet(t) {
		s, _ := hex.DecodeString(ww.seed)
		_, err := NewWallet(s, ww.network, ww.rpcURL)
		assert.EqualError(t, err, ErrInvalidRpcNode.Error())
	}
}

func TestDeriveAccount(t *testing.T) {
	for _, w := range testDeriveWallet(t) {
		s, _ := hex.DecodeString(w.seed)
		nw, err := NewWallet(s, w.network, w.rpcURL)
		require.NoError(t, err)
		dw, err := nw.DeriveAccount(w.index)
		require.NoError(t, err)
		assert.EqualValues(t, w.account, dw.Account())
	}

	for _, ww := range testWrongDerivePathWallet(t) {
		s, _ := hex.DecodeString(ww.seed)
		nw, err := NewWallet(s, ww.network, ww.rpcURL)
		require.NoError(t, err)
		_, err = nw.DeriveAccount(ww.index)
		assert.EqualError(t, err, ed25519hd.ErrWrongDerivePath.Error())
	}
}

// Deriving an account must not change the key the original wallet sends with.
func TestDeriveAccountKeepsParentSigner(t *testing.T) {
	w := testWallet(t)[0]
	s, _ := hex.DecodeString(w.seed)
	nw, err := NewWallet(s, w.network, w.rpcURL)
	require.NoError(t, err)
	dw, err := nw.DeriveAccount(1)
	require.NoError(t, err)
	require.NotEqual(t, nw.Account(), dw.Account())

	for _, x := range []*Wallet{nw, dw} {
		addrs, err := x.RPCClient().Signer.ListAddresses(context.Background())
		require.NoError(t, err)
		require.Len(t, addrs, 1)
		assert.EqualValues(t, x.Account(), addrs[0].String())
	}
}

func testWallet(t *testing.T) []wallet {
	return []wallet{
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			account: "tz1TFmv27hNN1CV4XFP5TceGzsmDCrWTdWpd",
			rpcURL:  fakeNode(t, testnetChainID),
			network: "testnet",
			index:   0,
			chainID: testnetChainID,
		},
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			account: "tz1TFmv27hNN1CV4XFP5TceGzsmDCrWTdWpd",
			rpcURL:  fakeNode(t, mainnetChainID),
			network: "livenet",
			index:   0,
			chainID: mainnetChainID,
		},
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			account: "tz1TFmv27hNN1CV4XFP5TceGzsmDCrWTdWpd",
			rpcURL:  fakeNode(t, mainnetChainID),
			network: "livenet",
			index:   0,
			chainID: mainnetChainID,
		},
	}
}

func testDeriveWallet(t *testing.T) []wallet {
	return []wallet{
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			account: "tz1TFmv27hNN1CV4XFP5TceGzsmDCrWTdWpd",
			rpcURL:  fakeNode(t, testnetChainID),
			network: "testnet",
			index:   0,
		},
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			account: "tz1b4FWeKgXysDkeeHMaxy516PXB3Lni6Rpa",
			rpcURL:  fakeNode(t, mainnetChainID),
			network: "livenet",
			index:   1,
		},
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			account: "tz1ZRqZEaiwyrMGtZDfxhtMjqijaNy5oFpgK",
			rpcURL:  fakeNode(t, mainnetChainID),
			network: "livenet",
			index:   2,
		},
	}
}

func testWrongNetworkWallet(t *testing.T) []wallet {
	return []wallet{
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			account: "tz1TFmv27hNN1CV4XFP5TceGzsmDCrWTdWpd",
			rpcURL:  fakeNode(t, testnetChainID),
			network: "livenet",
		},
	}
}

func testWrongSeedSizeWallet(t *testing.T) []wallet {
	return []wallet{
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707feded",
			rpcURL:  fakeNode(t, testnetChainID),
			network: "livenet",
		},
		{
			seed:    "063cafb67",
			rpcURL:  fakeNode(t, mainnetChainID),
			network: "testnet",
		},
	}
}

func testWrongRpcNodeWallet(t *testing.T) []wallet {
	return []wallet{
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			rpcURL:  fakeBrokenNode(t),
			network: "livenet",
		},
	}
}

func testWrongDerivePathWallet(t *testing.T) []wallet {
	return []wallet{
		{
			seed:    "063cafb67a29cb2c567a4ecba7edc856a54403952272bffd492caaf9095a9442b208d9f0d2b75a7b1cda59819c245949b9d7e4826e7ace8e19a970a080707fed",
			rpcURL:  fakeNode(t, mainnetChainID),
			network: "livenet",
			index:   2147483648,
		},
	}
}
