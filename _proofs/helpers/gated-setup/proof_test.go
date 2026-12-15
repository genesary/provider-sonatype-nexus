//proof:target internal/helpers

package helpers

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/gate"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/manager"
)

// proofGateManager records the runnables added to it. Its other methods are
// never called by SetupGated.
type proofGateManager struct {
	ctrl.Manager

	runnables []manager.Runnable
}

func (m *proofGateManager) Add(r manager.Runnable) error {
	m.runnables = append(m.runnables, r)

	return nil
}

func TestProofGatedSetupErrorDelivered(t *testing.T) {
	gvk := schema.GroupVersionKind{Group: "iam.nexus.crossplane.io", Version: "v1alpha1", Kind: "Role"}
	errSetup := errors.New("setup failed")

	realGate := &gate.Gate[schema.GroupVersionKind]{}
	mgr := &proofGateManager{}
	opts := Options{}
	opts.Gate = realGate
	calls := make(chan struct{}, 10)

	err := SetupGated(mgr, opts, func(ctrl.Manager, Options) error {
		calls <- struct{}{}

		return errSetup
	}, gvk)
	if err != nil {
		t.Fatal(err)
	}

	// Satisfy the dependency repeatedly: the real gate must release once.
	for range 5 {
		realGate.Set(gvk, false)
		realGate.Set(gvk, true)
	}

	select {
	case <-calls:
	case <-time.After(5 * time.Second):
		t.Fatal("the gate never released setup")
	}

	select {
	case <-calls:
		t.Fatal("the gate released setup twice")
	case <-time.After(200 * time.Millisecond):
	}

	if len(mgr.runnables) != 1 {
		t.Fatalf("SetupGated added %d runnables, want 1", len(mgr.runnables))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := mgr.runnables[0].Start(ctx); !errors.Is(err, errSetup) {
		t.Fatalf("runnable returned %v, want the setup error", err)
	}
}
