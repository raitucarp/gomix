// Starts the workers of hyperscript's worker extension, which cannot start
// them by itself in this release. It sends each worker the address of
// hyperscript's script, read from document.currentScript, which is empty
// once the page has loaded. And the worker applies the functions it
// defines without hyperscript's runtime, so they are never defined.
//
// While hyperscript reads the page, document.currentScript answers with a
// start script of its own: it loads hyperscript in the worker, then has
// each program the worker reads applied with the runtime.
(function () {
  var hyperscript = document.querySelector('script[src*="/_hyperscript"]');
  if (!hyperscript || !window._hyperscript) {
    return;
  }

  function startWorker(scope) {
    var parse = scope._hyperscript.parse;
    scope._hyperscript.parse = function (source) {
      var program = parse(source);
      var apply = program.apply;
      program.apply = function (target, owner, args, runtime) {
        return apply.call(program, target, owner, args, runtime || scope._hyperscript.internals.runtime);
      };
      return program;
    };
  }

  var start = document.createElement("script");
  start.src = URL.createObjectURL(
    new Blob(["importScripts(" + JSON.stringify(hyperscript.src) + ");\n(" + startWorker.toString() + ")(self);\n"], {
      type: "text/javascript",
    }),
  );

  var native = Object.getOwnPropertyDescriptor(Document.prototype, "currentScript").get;
  window._hyperscript.addBeforeProcessHook(function () {
    Object.defineProperty(document, "currentScript", {
      configurable: true,
      get: function () {
        return native.call(document) || start;
      },
    });
  });
  window._hyperscript.addAfterProcessHook(function () {
    delete document.currentScript;
  });
})();
