package layout

// Tab is one tab of a tab bar: a link to a page of the site.
type Tab struct {
	Href  string
	Label string
	// Current marks the tab of the page that shows.
	Current bool
	// External opens the link in a new tab, with a note for a screen
	// reader.
	External bool
}

// TabBar is a row of tabs at the top of the content, such as the pages of
// a tool. Sub makes it the smaller bar of a part of the tool, under the
// main one.
type TabBar struct {
	// Label names the bar for a screen reader, such as "Codex pages".
	Label string
	Tabs  []Tab
	Sub   bool
}
