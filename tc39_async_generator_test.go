package sobek

import (
	"os"
	"testing"
)

// TestTC39AsyncGenerators runs the Test262 async generator subset. It is kept
// separate from TestTC39 so the larger suite can stay opt-in while the
// async generator implementation is verified.
func TestTC39AsyncGenerators(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	if _, err := os.Stat(tc39BASE); err != nil {
		t.Skipf("test262 checkout missing: %v", err)
	}
	ctx := &tc39TestCtx{
		base: tc39BASE,
	}
	ctx.init()
	t.Run("async-generators", func(t *testing.T) {
		ctx.t = t
		ctx.runTC39Tests("test/language/statements/async-generator")
		ctx.runTC39Tests("test/language/expressions/async-generator")
		ctx.runTC39Tests("test/built-ins/AsyncGeneratorFunction")
		ctx.runTC39Tests("test/built-ins/AsyncGeneratorPrototype")
		ctx.runTC39Tests("test/built-ins/AsyncFromSyncIteratorPrototype")
		ctx.runTC39Tests("test/built-ins/AsyncIteratorPrototype")
		ctx.runTC39Tests("test/language/statements/for-await-of")
		ctx.flush()
	})
}
