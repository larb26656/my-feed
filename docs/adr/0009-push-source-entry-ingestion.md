# Accept externally produced Entries through Push Sources

AI workflows and other external producers submit to named Push Sources through MCP or HTTP. A linkless submission creates a new Entry. A duplicate URL returns the owning Entry ID so the producer can explicitly replace its Entry Body while preserving reader state.

Entry Body carries full Markdown content separately from the short description and the optional original URL, so summaries and future extracted articles can be read in My Feed. An Entry with a body opens in a full-screen reader with access to the original when available. An Entry with only a URL opens the original.
