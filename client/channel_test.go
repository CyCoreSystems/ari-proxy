package client

import (
	"testing"

	"github.com/CyCoreSystems/ari-proxy/v5/internal/integration"
	"github.com/CyCoreSystems/ari-proxy/v5/messagebus"
	"github.com/CyCoreSystems/ari-proxy/v5/proxy"
	"github.com/CyCoreSystems/ari/v5"
	"github.com/inconshreveable/log15"
)

func TestChannelData(t *testing.T) {
	integration.TestChannelData(t, &srv{})
}

func TestChannelAnswer(t *testing.T) {
	integration.TestChannelAnswer(t, &srv{})
}

func TestChannelBusy(t *testing.T) {
	integration.TestChannelBusy(t, &srv{})
}

func TestChannelCongestion(t *testing.T) {
	integration.TestChannelCongestion(t, &srv{})
}

func TestChannelHangup(t *testing.T) {
	integration.TestChannelHangup(t, &srv{})
}

func TestChannelList(t *testing.T) {
	integration.TestChannelList(t, &srv{})
}

func TestChannelMute(t *testing.T) {
	integration.TestChannelMute(t, &srv{})
}

func TestChannelUnmute(t *testing.T) {
	integration.TestChannelUnmute(t, &srv{})
}

func TestChannelMOH(t *testing.T) {
	integration.TestChannelMOH(t, &srv{})
}

func TestChannelStopMOH(t *testing.T) {
	integration.TestChannelStopMOH(t, &srv{})
}

func TestChannelContinue(t *testing.T) {
	integration.TestChannelContinue(t, &srv{})
}

type fakeMessageBus struct {
	messagebus.Client
	lastReq *proxy.Request
}

func (f *fakeMessageBus) Request(topic string, req *proxy.Request) (*proxy.Response, error) {
	f.lastReq = req
	return &proxy.Response{
		Key: ari.NewKey(ari.ChannelKey, "staged-chan-1", ari.WithApp("test-app"), ari.WithNode("node-1")),
	}, nil
}

func TestChannelStageExternalMediaRequestKind(t *testing.T) {
	mb := &fakeMessageBus{}
	cl := &Client{
		core: &core{
			mbus:   mb,
			prefix: "ari.",
			log:    log15.New(),
		},
	}
	ch := &channel{c: cl}

	refKey := ari.NewKey(ari.ChannelKey, "ref-chan", ari.WithApp("test-app"), ari.WithNode("node-1"))
	handle, err := ch.StageExternalMedia(refKey, ari.ExternalMediaOptions{
		ExternalHost: "127.0.0.1:9000",
		Format:       "ulaw",
	})
	if err != nil {
		t.Fatalf("StageExternalMedia returned unexpected error: %v", err)
	}
	if handle == nil {
		t.Fatalf("expected non-nil channel handle")
	}
	if mb.lastReq == nil {
		t.Fatalf("expected proxy request to be sent")
	}
	if mb.lastReq.Kind != "ChannelStageExternalMedia" {
		t.Fatalf("expected request Kind %q, got %q", "ChannelStageExternalMedia", mb.lastReq.Kind)
	}
}
