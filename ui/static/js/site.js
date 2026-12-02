// The site's own script, next to eigen.js. The CSP blocks inline handlers,
// so behaviour hangs off data attributes and listens on the document.

// A form with data-confirm asks before it submits (Delete, for one).
document.addEventListener("submit", (event) => {
  const message = event.target.dataset.confirm;
  if (message && !confirm(message)) event.preventDefault();
});
