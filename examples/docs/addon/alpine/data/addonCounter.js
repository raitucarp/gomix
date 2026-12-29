// A counter: the count, and methods that change it.
function addonCounter() {
  return {
    count: 0,
    increment() {
      this.count++;
    },
    reset() {
      this.count = 0;
    },
  };
}
