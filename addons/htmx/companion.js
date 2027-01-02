// gomix's htmx extension: what the attributes gomix writes mean and htmx
// has no attribute for. The elements inside a stream swap in the server
// events they name, in data-sse-swap; a stream's unnamed messages are the
// event sse:message, for triggers; and a page gomix wrote without its
// optional head tags keeps its title when htmx swaps it in.
(() => {
  if (!window.htmx || typeof window.htmx.registerExtension !== "function") {
    return;
  }
  let api;

  // The attribute, written in event_stream.go with the same words, that
  // names the events an element swaps in, and the names of a stream's
  // unnamed messages: "message" where an element swaps them in, as
  // EventSource has it, and sse:message where a trigger listens for them.
  const swapAttribute = "data-sse-swap";
  const unnamedEvent = "message";
  const unnamedEventTrigger = "sse:message";

  // isNone is whether element's hx-swap is none: it swaps nothing in
  // itself.
  const isNone = (element) => /^none\b/.test((api.attributeValue(element, "hx-swap") || "").trim());

  // swapsOf are the elements of the stream element that swap event in:
  // those that name it and whose nearest stream is this one.
  const swapsOf = (stream, event) =>
    [stream, ...stream.querySelectorAll(`[${swapAttribute}]`)].filter(
      (element) =>
        element.hasAttribute(swapAttribute) &&
        element.closest("[hx-sse\\:connect]") === stream &&
        element.getAttribute(swapAttribute).split(",").map((name) => name.trim()).includes(event),
    );

  // swapIn swaps data into an element that swaps a server event in, as
  // its hx-target, hx-swap and hx-select say.
  const swapIn = (element, data) =>
    htmx.swap({
      sourceElement: element,
      target: api.attributeValue(element, "hx-target") || element,
      swap: `${api.attributeValue(element, "hx-swap") || htmx.config.defaultSwap} swapEmpty:false`,
      select: api.attributeValue(element, "hx-select"),
      selectOOB: api.attributeValue(element, "hx-select-oob"),
      text: data,
      transition: false,
    });

  htmx.registerExtension("gomix", {
    init(internalApi) {
      api = internalApi;
    },

    // htmx reads the title of a page it swaps in between <head> and
    // </head>, which gomix leaves out where a page needs neither; the
    // title is read here instead, unless the swap ignores it.
    htmx_before_swap(element, { ctx }) {
      if (ctx.title !== "" || typeof ctx.text !== "string" || !/<title[\s>]/i.test(ctx.text)) {
        return;
      }
      ctx.title = new DOMParser().parseFromString(ctx.text, "text/html").title;
    },

    // An unnamed message that an element swaps in, or that comes to a
    // stream whose hx-swap is none, goes on as the event sse:message,
    // which htmx dispatches on the stream's element and swaps in nowhere.
    htmx_sse_before_message(stream, detail) {
      const message = detail.message;
      if (!message.event && (isNone(stream) || swapsOf(stream, unnamedEvent).length > 0)) {
        message.event = unnamedEventTrigger;
      }
    },

    // Once a message has gone through, so a listener that cancels it
    // stops them too, the elements that name its event swap its data in.
    // An unnamed message htmx swapped into the stream's element is
    // dispatched as sse:message too.
    htmx_sse_after_message(stream, detail) {
      const message = detail.message;
      if (!message.event) {
        htmx.trigger(stream, unnamedEventTrigger, { data: message.data, id: message.id });
        return;
      }
      const event = message.event === unnamedEventTrigger ? unnamedEvent : message.event;
      for (const element of swapsOf(stream, event)) {
        swapIn(element, message.data);
      }
    },
  });
})();
