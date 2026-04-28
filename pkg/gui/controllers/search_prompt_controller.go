package controllers

import (
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type SearchPromptController struct {
	baseController
	c *ControllerCommon
}

var _ types.IController = &SearchPromptController{}

func NewSearchPromptController(
	c *ControllerCommon,
) *SearchPromptController {
	return &SearchPromptController{
		baseController: baseController{},
		c:              c,
	}
}

func (self *SearchPromptController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	return []*types.Binding{
		{
			Key:      gocui.KeyEnter,
			Modifier: gocui.ModNone,
			Handler:  self.confirm,
		},
		{
			Key:      opts.GetKey(opts.Config.Universal.Return),
			Modifier: gocui.ModNone,
			Handler:  self.cancel,
		},
		{
			Key:      opts.GetKey(opts.Config.Universal.PrevItem),
			Modifier: gocui.ModNone,
			Handler:  self.prevHistory,
		},
		{
			Key:      opts.GetKey(opts.Config.Universal.NextItem),
			Modifier: gocui.ModNone,
			Handler:  self.nextHistory,
		},
		{
			Key:         'n',
			Modifier:    gocui.ModNone,
			Handler:     self.findNext,
			Description: "Next match",
		},
		{
			Key:         'N',
			Modifier:    gocui.ModNone,
			Handler:     self.findPrev,
			Description: "Previous match",
		},
		{
			Key:         '\\',
			Modifier:    gocui.ModNone,
			Handler:     self.toggleRegex,
			Description: "Toggle regex mode",
		},
		{
			Key:         'q',
			Modifier:    gocui.ModNone,
			Handler:     self.showHistory,
			Description: "Show search history",
		},
	}
}

func (self *SearchPromptController) Context() types.Context {
	return self.context()
}

func (self *SearchPromptController) context() types.Context {
	return self.c.Contexts().Search
}

func (self *SearchPromptController) confirm() error {
	return self.c.Helpers().Search.Confirm()
}

func (self *SearchPromptController) cancel() error {
	return self.c.Helpers().Search.CancelPrompt()
}

func (self *SearchPromptController) prevHistory() error {
	self.c.Helpers().Search.ScrollHistory(1)
	return nil
}

func (self *SearchPromptController) nextHistory() error {
	self.c.Helpers().Search.ScrollHistory(-1)
	return nil
}

func (self *SearchPromptController) findNext() error {
	return self.c.Helpers().Search.FindNextMatch()
}

func (self *SearchPromptController) findPrev() error {
	return self.c.Helpers().Search.FindPrevMatch()
}

func (self *SearchPromptController) toggleRegex() error {
	self.c.Helpers().Search.ToggleRegexMode()
	return nil
}

func (self *SearchPromptController) showHistory() error {
	return self.c.Helpers().Search.ShowSearchHistoryMenu()
}
