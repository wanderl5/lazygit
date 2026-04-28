package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SearchAdvanced = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Advanced search features including backward search, regex, and history",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("branch")
		shell.EmptyCommit("apple-1")
		shell.EmptyCommit("banana-2")
		shell.EmptyCommit("cherry-3")
		shell.EmptyCommit("date-4")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("date-4").IsSelected(),
				Contains("cherry-3"),
				Contains("banana-2"),
				Contains("apple-1"),
			).
			Press(keys.Universal.StartSearchBackward).
			Tap(func() {
				t.ExpectSearch().
					Type("a").
					Confirm()
				t.Views().Search().IsVisible().Content(Contains("matches for 'a'"))
			}).
			Lines(
				Contains("date-4"),
				Contains("cherry-3"),
				Contains("banana-2"),
				Contains("apple-1").IsSelected(),
			).
			Press("n").
			Lines(
				Contains("date-4").IsSelected(),
				Contains("cherry-3"),
				Contains("banana-2"),
				Contains("apple-1"),
			).
			Press(keys.Universal.StartSearch).
			Tap(func() {
				t.ExpectSearch().
					Type("test").
					Confirm()
				t.Views().Search().IsVisible()
			}).
			Press(keys.Universal.StartSearch).
			Tap(func() {
				t.Views().Search().Press(keys.Universal.PrevItem)
				t.Views().Search().Content(Contains("test"))
			})
	},
})