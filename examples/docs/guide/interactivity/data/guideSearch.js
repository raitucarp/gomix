// A search field that searches when typing pauses or Enter is pressed,
// once for each new query.
function guideSearch() {
  return {
    query: "",
    searches: 0,
    searched: "",
    search() {
      const query = this.query.trim();
      if (query === "" || query === this.searched) {
        return;
      }
      this.searched = query;
      this.searches++;
    },
    get summary() {
      if (this.searches === 0) {
        return "Nothing searched yet.";
      }
      return "Search " + this.searches + ": \u201c" + this.searched + "\u201d";
    },
  };
}
