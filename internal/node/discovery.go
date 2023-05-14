package node

import (
	"context"
	"fmt"
	"sync"

	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
	drouting "github.com/libp2p/go-libp2p/p2p/discovery/routing"
	dutil "github.com/libp2p/go-libp2p/p2p/discovery/util"
	"github.com/multiformats/go-multiaddr"
	log "github.com/sirupsen/logrus"
)

const RendezvousString = "go-p2p-relayer/1.0.0"

// SetupDHT initializes a Kademlia DHT for peer discovery and bootstraps it.
func SetupDHT(ctx context.Context, h host.Host, bootstrapPeers []string) (*dht.IpfsDHT, error) {
	kdht, err := dht.New(ctx, h, dht.Mode(dht.ModeAutoServer))
	if err != nil {
		return nil, fmt.Errorf("creating DHT: %w", err)
	}

	if err := kdht.Bootstrap(ctx); err != nil {
		return nil, fmt.Errorf("bootstrapping DHT: %w", err)
	}

	var wg sync.WaitGroup
	for _, peerAddr := range bootstrapPeers {
		ma, err := multiaddr.NewMultiaddr(peerAddr)
		if err != nil {
			log.WithError(err).WithField("addr", peerAddr).Warn("invalid bootstrap peer address")
			continue
		}

		pi, err := peer.AddrInfoFromP2pAddr(ma)
		if err != nil {
			log.WithError(err).WithField("addr", peerAddr).Warn("invalid bootstrap peer info")
			continue
		}

		wg.Add(1)
		go func(pi peer.AddrInfo) {
			defer wg.Done()
			if err := h.Connect(ctx, pi); err != nil {
				log.WithError(err).WithField("peer", pi.ID).Warn("failed to connect to bootstrap peer")
			} else {
				log.WithField("peer", pi.ID).Info("connected to bootstrap peer")
			}
		}(*pi)
	}
	wg.Wait()

	routingDiscovery := drouting.NewRoutingDiscovery(kdht)
	dutil.Advertise(ctx, routingDiscovery, RendezvousString)

	log.Info("DHT peer discovery initialized")
	return kdht, nil
}

// SetupMDNS initializes mDNS for local network peer discovery.
func SetupMDNS(h host.Host) error {
	notifee := &mdnsNotifee{host: h}
	svc := mdns.NewMdnsService(h, RendezvousString, notifee)
	if err := svc.Start(); err != nil {
		return fmt.Errorf("starting MDNS: %w", err)
	}
	log.Info("MDNS peer discovery initialized")
	return nil
}

type mdnsNotifee struct {
	host host.Host
}

func (n *mdnsNotifee) HandlePeerFound(pi peer.AddrInfo) {
	if pi.ID == n.host.ID() {
		return
	}
	log.WithField("peer", pi.ID).Info("discovered peer via MDNS")
	if err := n.host.Connect(context.Background(), pi); err != nil {
		log.WithError(err).WithField("peer", pi.ID).Warn("failed to connect to MDNS peer")
	}
}
