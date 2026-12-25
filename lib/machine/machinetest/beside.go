package machinetest

import (
	"slices"

	"github.com/devsy-org/providers/lib/machine"
)

func createBesideAnother(r *run, step string) {
	if _, ok := r.engine().Driver.(machine.Marker); !ok {
		r.t.Skip("provider does not mark what a create makes")
	}
	other := r.h.Engine(r.t, r.id, r.t.TempDir())
	ctx, otherCtx := r.ctx(), r.ctx()
	var theirs []string
	r.h.Faults.Interrupt(step, func() {
		before := r.added()
		_ = other.Create(otherCtx)
		for _, id := range r.added() {
			if !slices.Contains(before, id) {
				theirs = append(theirs, id)
			}
		}
		r.h.Faults.Fail(step)
	})
	if err := r.engine().Create(ctx); err == nil {
		r.t.Fatalf("create succeeded although %s failed", step)
	}
	if step == r.h.Faults.CreateSteps[0] && len(theirs) == 0 {
		r.t.Fatal("the other computer made nothing, so this case checked nothing")
	}
	r.stillThere("the failed create", theirs)
	r.must("delete", r.engine().Delete(r.ctx()))
	r.stillThere("delete", theirs)
	r.must("delete from the other computer", other.Delete(r.ctx()))
	r.must("delete again", r.engine().Delete(r.ctx()))
	r.nothingLeft()
}

func (r *run) stillThere(after string, want []string) {
	r.t.Helper()
	now := r.added()
	for _, id := range want {
		if !slices.Contains(now, id) {
			r.t.Fatalf("%s removed %s, which another computer made", after, id)
		}
	}
}
