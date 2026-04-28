package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type SearchControllerFactory struct {
	c *ControllerCommon
}

func NewSearchControllerFactory(c *ControllerCommon) *SearchControllerFactory {
	return &SearchControllerFactory{
		c: c,
	}
}

func (self *SearchControllerFactory) Create(context types.ISearchableContext) *SearchController {
	return &SearchController{
		baseController: baseController{},
		c:              self.c,
		context:        context,
	}
}

type SearchController struct {
	baseController
	c *ControllerCommon

	context types.ISearchableContext
}

func (self *SearchController) Context() types.Context {
	return self.context
}

func (self *SearchController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	return []*types.Binding{
		{
			Key:         opts.GetKey(opts.Config.Universal.StartSearch),
			Handler:     self.OpenSearchPrompt,
			Description: self.c.Tr.StartSearch,
		},
		{
			Key:         opts.GetKey(opts.Config.Universal.StartSearchBackward),
			Handler:     self.OpenSearchPromptBackward,
			Description: self.c.Tr.StartSearchBackward,
		},
		{
			Key:         opts.GetKey(opts.Config.Universal.NextMatch),
			Handler:     self.FindNextMatch,
			Description: self.c.Tr.NextMatch,
			Tag:         "navigation",
		},
		{
			Key:         opts.GetKey(opts.Config.Universal.PrevMatch),
			Handler:     self.FindPrevMatch,
			Description: self.c.Tr.PrevMatch,
			Tag:         "navigation",
		},
	}
}

func (self *SearchController) FindNextMatch() error {
	return self.c.Helpers().Search.FindNextMatch()
}

func (self *SearchController) FindPrevMatch() error {
	return self.c.Helpers().Search.FindPrevMatch()
}

func (self *SearchController) OpenSearchPrompt() error {
	return self.c.Helpers().Search.OpenSearchPrompt(self.context)
}

func (self *SearchController) OpenSearchPromptBackward() error {
	return self.c.Helpers().Search.OpenSearchPromptWithDirection(self.context, types.SearchDirectionBackward)
}
