package memberlist

import (
	"io"
	"log"
	"testing"
)

// TestSuspectNodeHigherIncarnationSupersedesExistingSuspect verifies SWIM's
// partial order Alive(i) < Suspect(i) < Dead(i) < Alive(i+1): when a node is
// already suspected at incarnation i and a suspect message arrives for
// incarnation i+1 (even from the same origin), state.Incarnation must advance
// to i+1 so a delayed Alive(i+1) cannot resurrect the node and timer expiry
// emits Dead(i+1) rather than stale Dead(i).
func TestSuspectNodeHigherIncarnationSupersedesExistingSuspect(t *testing.T) {
	c := DefaultLocalConfig()
	c.Name = "local-node"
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

	a1 := alive{Node: "peer1", Addr: []byte{127, 0, 0, 2}, Port: 8000, Incarnation: 1, Vsn: m.config.BuildVsnArray()}
	m.aliveNode(&a1, nil, false)

	// Suspect peer1 at incarnation 1 from "originA".
	s1 := suspect{Node: "peer1", Incarnation: 1, From: "originA"}
	m.suspectNode(&s1)

	m.nodeLock.RLock()
	state := m.nodeMap["peer1"]
	initState, initInc := state.State, state.Incarnation
	m.nodeLock.RUnlock()
	if initState != StateSuspect || initInc != 1 {
		t.Fatalf("expected StateSuspect@1, got state=%v inc=%d", initState, initInc)
	}

	// Receive a higher-incarnation suspect (inc=2) from the same origin
	// (peer1 refuted to 2 elsewhere, then became suspect again at 2).
	m.broadcasts.Reset()
	s2 := suspect{Node: "peer1", Incarnation: 2, From: "originA"}
	m.suspectNode(&s2)

	m.nodeLock.RLock()
	gotInc := state.Incarnation
	gotState := state.State
	m.nodeLock.RUnlock()
	if gotInc != 2 || gotState != StateSuspect {
		t.Fatalf("SWIM VIOLATION: higher-incarnation suspect(2) was dropped; state=%v inc=%d (want StateSuspect@2)",
			gotState, gotInc)
	}

	// A delayed alive(2) MUST NOT override suspect(2)!
	a2 := alive{Node: "peer1", Addr: []byte{127, 0, 0, 2}, Port: 8000, Incarnation: 2, Vsn: m.config.BuildVsnArray()}
	m.aliveNode(&a2, nil, false)

	m.nodeLock.RLock()
	afterState := state.State
	afterInc := state.Incarnation
	m.nodeLock.RUnlock()
	if afterState != StateSuspect || afterInc != 2 {
		t.Fatalf("SWIM PRECEDENCE VIOLATION: delayed alive(2) overrode suspect(2): state=%v inc=%d", afterState, afterInc)
	}
}
