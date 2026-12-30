// A list rendered with x-for, and a method that adds to it until no
// fruit is left to add.
function addonFruits() {
  const more = ["Mango", "Papaya", "Lychee", "Guava"];
  return {
    fruits: ["Apple", "Banana", "Cherry"],
    get full() {
      return this.fruits.length >= 3 + more.length;
    },
    add() {
      if (!this.full) {
        this.fruits.push(more[this.fruits.length - 3]);
      }
    },
  };
}
