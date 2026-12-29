// A button that adds an item to the shared addonCart store.
function addonCartButton() {
  return {
    add() {
      Alpine.store("addonCart").add();
    },
  };
}
