// The site's own script, next to eigen.js. The CSP blocks inline handlers,
// so behaviour hangs off data attributes and listens on the document.

// A form with data-confirm asks before it submits (Delete, for one). eigen.js
// stops the click and asks in its dialog; on yes it fires eigen:confirmed on
// the form, and only then does the form submit.
document.addEventListener("eigen:confirmed", (event) => {
  event.target.closest("form")?.submit();
});
