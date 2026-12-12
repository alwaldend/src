package reconcile

import (
	"context"
	"errors"
	"fmt"
	"time"

	ankiascodepb "git.alwaldend.com/alwaldend/src/projects/anki_as_code/api/ankiascodepb"
	"git.alwaldend.com/alwaldend/src/projects/anki_as_code/internal/resource"
	"git.alwaldend.com/alwaldend/src/projects/anki_as_code/internal/state"
	"github.com/ankitects/anki/proto/anki/notes"
	"google.golang.org/protobuf/proto"
)

// Reconciler executes prepared plans using caller-owned native resources and state.
type Reconciler struct {
	// resources supplies generated Anki clients on the prepared connection.
	resources *resource.Store
	// states persists bindings in the namespace captured by the caller.
	states *state.Store
}

// New borrows stores for the same prepared collection and state namespace.
// The caller owns connection, process and collection lifetime.
func New(resources *resource.Store, states *state.Store) *Reconciler {
	return &Reconciler{resources: resources, states: states}
}

// Apply executes a supplied plan without loading configs or discovering resources.
// It rejects stale stored state before writes and leaves the supplied plan unchanged.
// Callers own snapshot freshness and exclusive offline access. Database writes may
// persist after a later failure; archive publication belongs to the collection owner.
func (reconciler *Reconciler) Apply(ctx context.Context, planned *ankiascodepb.CollectionPlan) (bool, error) {
	if planned == nil || planned.ExpectedState == nil || planned.ProposedBindings == nil {
		return false, fmt.Errorf("prepared collection plan is required")
	}
	stored, err := reconciler.states.Dump(ctx)
	if err != nil {
		return false, fmt.Errorf("read execution state: %w", err)
	}
	if !proto.Equal(stored, planned.ExpectedState) {
		return false, fmt.Errorf("stored bindings changed since planning; build a fresh plan")
	}
	run := applier{resources: reconciler.resources, plan: planned, bindings: proto.CloneOf(planned.ProposedBindings)}
	if err := run.execute(ctx); err != nil {
		return false, run.discardUnboundNotes(ctx, fmt.Errorf("execute collection plan: %w", err))
	}
	recorded := &ankiascodepb.State{Version: stored.Version, Resources: run.bindings}
	if stored.Resources == nil && proto.Equal(recorded.Resources, &ankiascodepb.Resources{}) {
		recorded.Resources = nil
	}
	stateChanged := !proto.Equal(stored, recorded)
	if stateChanged {
		if _, err := reconciler.states.Replace(ctx, recorded); err != nil {
			failure := fmt.Errorf("persist executed bindings: %w", err)
			// A lost response can conceal a successful commit. Compensate
			// only when the original state is still authoritative.
			check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
			current, readErr := reconciler.states.Dump(check)
			cancel()
			if readErr == nil && proto.Equal(current, stored) {
				failure = run.discardUnboundNotes(ctx, failure)
			} else if len(run.addedNotes) != 0 && (readErr != nil || !proto.Equal(current, recorded)) {
				failure = fmt.Errorf("verify note bindings %v before retry: %w", run.addedNotes, failure)
			}
			return false, errors.Join(failure, readErr)
		}
	}
	return run.changed || stateChanged, nil
}

// discardUnboundNotes removes only newly created notes from a failed attempt.
func (run *applier) discardUnboundNotes(ctx context.Context, failure error) error {
	if len(run.addedNotes) == 0 {
		return failure
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	request := &notes.RemoveNotesRequest{NoteIds: run.addedNotes}
	if _, err := run.resources.Notes.RemoveNotes(cleanup, request); err != nil {
		return errors.Join(failure, fmt.Errorf("remove unbound notes %v before retry: %w", run.addedNotes, err))
	}
	return failure
}
