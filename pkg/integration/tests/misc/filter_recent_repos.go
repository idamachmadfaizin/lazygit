package misc

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FilterRecentRepos = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Switching to a recent repository by typing part of its name",
	ExtraCmdArgs: []string{},
	ExtraEnvVars: map[string]string{
		"SHOW_RECENT_REPOS": "true",
	},
	Skip: false,
	SetupConfig: func(cfg *config.AppConfig) {
		// the first entry is the repo we're in, so it isn't offered
		current, _ := filepath.Abs(".")
		other, _ := filepath.Abs("../other")
		target, _ := filepath.Abs("../target")
		_ = cfg.UpdateAppState(func(state *config.AppState) {
			state.RecentRepos = []string{current, other, target}
		})
	},
	SetupRepo: func(shell *Shell) {
		shell.CloneNonBare("other")
		shell.CloneNonBare("target")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.ExpectPopup().Menu().Title(Equals("Recent repositories"))

		// j and k are filter text right away rather than navigation, and stay so
		// after escape has cleared the filter
		t.GlobalPress(config.Keybinding{"j"})
		t.Views().MenuFilter().Content(Equals("j"))
		t.GlobalPress(keys.Universal.Return)
		t.Views().MenuFilter().IsInvisible()
		t.GlobalPress(config.Keybinding{"k"})
		t.Views().MenuFilter().Content(Equals("k"))
		t.GlobalPress(keys.Universal.Return)

		t.ExpectPopup().Menu().
			Title(Equals("Recent repositories")).
			Filter("target").
			Lines(Contains("target").IsSelected()).
			Confirm()

		t.Views().Status().Content(Contains("target → master"))
	},
})
