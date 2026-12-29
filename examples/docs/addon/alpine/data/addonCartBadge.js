// A badge that shows how many items the shared addonCart store holds.
function addonCartBadge() {
  return {
    get items() {
      return Alpine.store("addonCart").items;
    },
  };
}
