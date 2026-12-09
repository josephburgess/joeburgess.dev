// type allcaps anywhere on the page (not in an input) to toggle it
let keys = "";
document.addEventListener("keydown", (e) => {
  if (e.target.matches("input, textarea")) return;
  keys = (keys + e.key.toLowerCase()).slice(-7);
  if (keys === "allcaps") document.body.classList.toggle("allcaps");
});

console.log(
  "%chello inspector%c\nit's all server-rendered go I'm afraid! sorry to disappoint.\nsource: github.com/josephburgess/joeburgess.dev\n\ntry typing allcaps on the page :)",
  "color:#ebbcba;font-family:monospace;font-size:16px;font-weight:bold",
  "color:#908caa;font-family:monospace"
);
