package sobek

import (
	"os"
	"testing"
)

func TestTC39TopLevelAwait(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	if _, err := os.Stat(tc39BASE); err != nil {
		t.Skipf("test262 checkout missing: %v", err)
	}
	ctx := &tc39TestCtx{base: tc39BASE}
	ctx.init()
	t.Run("top-level-await", func(t *testing.T) {
		ctx.t = t
		ctx.runTC39Tests("test/language/module-code/top-level-await")
		ctx.flush()
	})
}
