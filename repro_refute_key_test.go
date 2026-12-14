package memberlist

import (
	"io"
	"log"
	"testing"
)

// TestRefuteInvalidatesPriorSelfBroadcast verifies that refute() keys its
// broadcast by the node's Name (matching aliveNode/suspectNode/deadNode) rather
// than me.Addr.String(), so that refuting invalidates any older queued self
// broadcast and a subsequent Leave()/deadNode invalidates the refutation.
func TestRefuteInvalidatesPriorSelfBroadcast(t *testing.T) {
	c := DefaultLocalConfig()
	c.Name = "node-alpha"
	c.BindAddr = "127.0.0.1"
	c.BindPort = 0
	c.Logger = log.New(io.Discard, "", 0)

	m, err := Create(c)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	defer func() {
		if err := m.Shutdown(); err != nil {
			t.Fatal(err)
		}
	}()

	// Ensure a queued self-alive broadcast exists under Name "node-alpha".
	m.broadcasts.Reset()
	m.nodeLock.Lock()
	me := m.nodeMap[c.Name]
	inc0 := me.Incarnation
	m.encodeAndBroadcast(me.Name, aliveMsg, alive{
		Incarnation: inc0,
		Node:        me.Name,
		Addr:        me.Addr,
		Port:        me.Port,
		Meta:        me.Meta,
		Vsn:         m.config.BuildVsnArray(),
	})
	m.nodeLock.Unlock()

	if got := m.broadcasts.NumQueued(); got != 1 {
		t.Fatalf("expected 1 queued broadcast before refute, got %d", got)
	}

	// Suspecting ourselves triggers refute(), which MUST invalidate the stale
	// self-alive broadcast so only 1 broadcast (the new higher-incarnation alive)
	// remains queued.
	m.suspectNode(&suspect{Node: c.Name, Incarnation: inc0, From: "peer1"})

	if got := m.broadcasts.NumQueued(); got != 1 {
		t.Fatalf("refute() failed to invalidate prior broadcast for %q (used IP %q as broadcast key?): NumQueued=%d, want 1",
			c.Name, me.Addr.String(), got)
	}
}
