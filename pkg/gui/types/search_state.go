package types

import (
	"github.com/jesseduffield/gocui"
)

type SearchType int

const (
	SearchTypeNone SearchType = iota
	SearchTypeSearch
	SearchTypeFilter
)

type SearchDirection int

const (
	SearchDirectionForward SearchDirection = iota
	SearchDirectionBackward
)

type SearchOptions struct {
	Direction    SearchDirection
	UseRegex     bool
	CaseSensitive bool
}

type SearchState struct {
	Context          Context
	PrevSearchIndex  int
	Options          *SearchOptions
	CurrentMatchIdx  int
	MatchCount       int
	MatchPositions   []gocui.SearchPosition
}

func NewSearchState() *SearchState {
	return &SearchState{
		PrevSearchIndex: -1,
		Options: &SearchOptions{
			Direction:    SearchDirectionForward,
			UseRegex:     false,
			CaseSensitive: false,
		},
		CurrentMatchIdx: -1,
		MatchCount:      0,
		MatchPositions:  make([]gocui.SearchPosition, 0),
	}
}

func (self *SearchState) SearchType() SearchType {
	switch self.Context.(type) {
	case IFilterableContext:
		return SearchTypeFilter
	case ISearchableContext:
		return SearchTypeSearch
	default:
		return SearchTypeNone
	}
}

func (self *SearchState) SetSearchDirection(direction SearchDirection) {
	if self.Options != nil {
		self.Options.Direction = direction
	}
}

func (self *SearchState) SetUseRegex(useRegex bool) {
	if self.Options != nil {
		self.Options.UseRegex = useRegex
	}
}

func (self *SearchState) SetCaseSensitive(caseSensitive bool) {
	if self.Options != nil {
		self.Options.CaseSensitive = caseSensitive
	}
}

func (self *SearchState) ResetMatchState() {
	self.CurrentMatchIdx = -1
	self.MatchCount = 0
	self.MatchPositions = make([]gocui.SearchPosition, 0)
}

func (self *SearchState) SetMatchPositions(positions []gocui.SearchPosition) {
	self.MatchPositions = positions
	self.MatchCount = len(positions)
	self.CurrentMatchIdx = -1
}

func (self *SearchState) GetCurrentMatchPosition() (gocui.SearchPosition, bool) {
	if self.CurrentMatchIdx >= 0 && self.CurrentMatchIdx < len(self.MatchPositions) {
		return self.MatchPositions[self.CurrentMatchIdx], true
	}
	return gocui.SearchPosition{}, false
}

func (self *SearchState) NextMatch() {
	if self.MatchCount > 0 {
		self.CurrentMatchIdx = (self.CurrentMatchIdx + 1) % self.MatchCount
	}
}

func (self *SearchState) PrevMatch() {
	if self.MatchCount > 0 {
		self.CurrentMatchIdx = (self.CurrentMatchIdx - 1 + self.MatchCount) % self.MatchCount
	}
}
