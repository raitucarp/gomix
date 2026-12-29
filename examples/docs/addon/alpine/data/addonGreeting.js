// A greeting for the name typed into a field bound with x-model.
function addonGreeting() {
  return {
    name: "",
    get greeting() {
      return this.name.trim() === "" ? "Type your name." : "Hello, " + this.name.trim() + "!";
    },
  };
}
