package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SearchBackward = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Search backward for a commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("branch")
		shell.EmptyCommit("apple")
		shell.EmptyCommit("banana")
		shell.EmptyCommit("cherry")
		shell.EmptyCommit("date")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("date").IsSelected(),
				Contains("cherry"),
				Contains("banana"),
				Contains("apple"),
			).
			Press(keys.Universal.StartSearchBackward).
			Tap(func() {
				t.ExpectSearch().
					Type("a").
					Confirm()
				t.Views().Search().IsVisible().Content(Contains("matches for 'a'"))
			}).
			Lines(
				Contains("date"),
				Contains("cherry"),
				Contains("banana"),
				Contains("apple").IsSelected(),
			).
			Press("n").
			Tap(func() {
				t.Views().Search().IsVisible().Content(Contains("matches for 'a'"))
			}).
			Lines(
				Contains("date").IsSelected(),
				Contains("cherry"),
				Contains("banana"),
				Contains("apple"),
			)
	},
})

var SearchRegex = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Search with regex pattern",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("branch")
		shell.EmptyCommit("test-one")
		shell.EmptyCommit("test-two")
		shell.EmptyCommit("other-three")
		shell.EmptyCommit("test-three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Universal.StartSearch).
			Tap(func() {
				t.ExpectSearch().
					Type("test-.").
					Confirm()
				t.Views().Search().IsVisible().Content(Contains("matches for 'test-.'"))
			}).
			Lines(
				Contains("test-three").IsSelected(),
				Contains("other-three"),
				Contains("test-two"),
				Contains("test-one"),
			).
			Press("n").
			Lines(
				Contains("test-three"),
				Contains("other-three"),
				Contains("test-two").IsSelected(),
				Contains("test-one"),
			).
			Press("n").
			Lines(
				Contains("test-three"),
				Contains("other-three"),
				Contains("test-two"),
				Contains("test-one").IsSelected(),
			)
	},
})

var SearchLiveHighlight = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Search with live highlighting",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("branch")
		shell.EmptyCommit("first-item")
		shell.EmptyCommit("second-item")
		shell.EmptyCommit("third-item")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Universal.StartSearch).
			Tap(func() {
				t.ExpectSearch().
					Type("item")
				t.Views().Search().IsVisible().Content(Contains("Search: item"))
			})
	},
})

var SearchHistory = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Search history functionality",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("branch")
		shell.EmptyCommit("one")
		shell.EmptyCommit("two")
		shell.EmptyCommit("three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Universal.StartSearch).
			Tap(func() {
				t.ExpectSearch().
					Type("one").
					Confirm()
			}).
			Press(keys.Universal.StartSearch).
			Tap(func() {
				t.ExpectSearch().
					Type("two").
					Confirm()
			}).
			Press(keys.Universal.StartSearch).
			Tap(func() {
				t.Views().Search().Press(keys.Universal.PrevItem)
				t.Views().Search().Content(Contains("two"))
			})
	},
})