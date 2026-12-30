// On the missing page: lists the pages its address most likely meant,
// from the search's list of pages, and carries what a reader types in the
// search box into the search palette.
(() => {
  // normal is an address as it is compared: decoded, in lower case, with
  // no trailing slash, index or .html ending.
  const normal = (address) => {
    let path = address;
    try {
      path = decodeURIComponent(address);
    } catch {}
    return path
      .toLowerCase()
      .replace(/\.html?$/, "")
      .replace(/\/index$/, "")
      .replace(/\/+$/, "");
  };

  const lastSegment = (path) => path.slice(path.lastIndexOf("/") + 1);

  // distance is the number of letters to add, remove or change to turn
  // one text into the other.
  const distance = (from, to) => {
    let previous = Array.from({ length: to.length + 1 }, (_, index) => index);
    for (let row = 1; row <= from.length; row++) {
      const current = [row];
      for (let column = 1; column <= to.length; column++) {
        const change = from[row - 1] === to[column - 1] ? 0 : 1;
        current[column] = Math.min(previous[column] + 1, current[column - 1] + 1, previous[column - 1] + change);
      }
      previous = current;
    }
    return previous[to.length];
  };

  // likeness is 1 for equal texts and falls towards 0 as they differ.
  const likeness = (from, to) => 1 - distance(from, to) / Math.max(from.length, to.length, 1);

  const parent = (path) => path.slice(0, path.lastIndexOf("/"));

  // score is how much a page's address looks like the missing one. The
  // last parts weigh most, so a page that moved to another section is
  // found too; one in the same section, or whose last part starts with
  // the missing one, scores more. The whole address counts a little.
  const score = (wanted, candidate) => {
    const wantedLast = lastSegment(wanted);
    const candidateLast = lastSegment(candidate);
    let last = likeness(wantedLast, candidateLast);
    if (wantedLast.length >= 3 && candidateLast.startsWith(wantedLast)) {
      last = Math.max(last, 0.8);
    }
    if (parent(wanted) === parent(candidate)) {
      last += 0.1;
    }
    return Math.max(last, likeness(wanted, candidate) - 0.15);
  };

  // closeness is the score of the missing address, or of its parent less
  // a little more, for an address with a part too many.
  const closeness = (wanted, candidate) => {
    const shorter = parent(wanted);
    return Math.max(score(wanted, candidate), shorter ? score(shorter, candidate) - 0.3 : 0);
  };

  // guess keeps the three pages that look most like the missing address,
  // if they look alike enough and nearly as alike as the best.
  const guess = (missing, pages) => {
    const wanted = normal(missing);
    if (!wanted) {
      return [];
    }
    const ranked = pages
      .filter(([address]) => normal(address))
      .map(([address, title]) => ({ address, title, score: closeness(wanted, normal(address)) }))
      .filter((page) => page.score >= 0.7)
      .sort((first, second) => second.score - first.score || first.address.length - second.address.length);
    return ranked.filter((page) => page.score >= ranked[0].score - 0.15).slice(0, 3);
  };

  // showGuesses loads the search's list, whose address the guesses hold,
  // and lists the guesses. Each command of the list that goes to a page
  // carries its address and title.
  const showGuesses = async (guesses) => {
    const list = guesses.querySelector("ul");
    const template = guesses.querySelector("template");
    if (!list || !template) {
      return;
    }
    let found;
    try {
      const reply = await fetch(guesses.dataset.notFoundGuesses);
      if (!reply.ok) {
        return;
      }
      const searchList = new DOMParser().parseFromString(await reply.text(), "text/html");
      const pages = [...searchList.querySelectorAll("[data-href]")].map((command) => [command.dataset.href, command.dataset.label]);
      found = guess(window.location.pathname, pages);
    } catch {
      return;
    }
    for (const page of found) {
      const entry = template.content.firstElementChild.cloneNode(true);
      const link = entry.querySelector("a");
      const [title, address] = link.children;
      link.href = page.address;
      title.textContent = page.title;
      address.textContent = page.address;
      list.append(entry);
    }
    guesses.hidden = found.length === 0;
  };

  // A key typed on the search box opens the palette with the key in its
  // input. Space and Enter still press the box.
  const carryTyping = (box, dialog) => {
    const input = dialog.querySelector("[data-part=input]");
    if (!input) {
      return;
    }
    box.addEventListener("keydown", (event) => {
      if (event.key.length !== 1 || event.key === " " || event.ctrlKey || event.metaKey || event.altKey) {
        return;
      }
      event.preventDefault();
      if (!dialog.open) {
        dialog.showModal();
      }
      input.focus();
      input.value += event.key;
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });
  };

  // The search box opens the palette's dialog, named by its commandfor.
  // The router never swaps this page in, since a missing address fails,
  // so it starts once, when it loads.
  const start = () => {
    const guesses = document.querySelector("[data-not-found-guesses]");
    if (guesses) {
      showGuesses(guesses);
    }
    const box = document.querySelector("[data-not-found-search]");
    const dialog = box && document.getElementById(box.getAttribute("commandfor"));
    if (dialog) {
      carryTyping(box, dialog);
    }
  };
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start, { once: true });
  } else {
    start();
  }
})();
