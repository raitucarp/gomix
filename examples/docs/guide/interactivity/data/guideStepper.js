// A quantity between a minimum and a maximum.
function guideStepper() {
  return {
    quantity: 1,
    minimum: 1,
    maximum: 5,
    get atMinimum() {
      return this.quantity <= this.minimum;
    },
    get atMaximum() {
      return this.quantity >= this.maximum;
    },
    increase() {
      if (!this.atMaximum) {
        this.quantity++;
      }
    },
    decrease() {
      if (!this.atMinimum) {
        this.quantity--;
      }
    },
  };
}
