// a tiny fake shell for the home page prompt
const shell = document.querySelector(".shell");

if (shell) {
  const out = shell.querySelector(".shell-out");
  const input = shell.querySelector("input");
  const { location, temp, condition } = shell.dataset;

  const print = (text, cls) => {
    const line = document.createElement("p");
    line.textContent = text;
    if (cls) line.className = cls;
    out.append(line);
    while (out.children.length > 12) out.firstChild.remove();
  };

  const run = (cmd) => {
    const [name, ...args] = cmd.toLowerCase().split(/\s+/);
    if (name === "clear") return out.replaceChildren();

    print("$ " + cmd, "dim");
    switch (name) {
      case "help":
        print("ls  cat about  weather  whoami  clear  help");
        break;
      case "ls":
        print("projects/  blog/  about.txt");
        break;
      case "cat":
        if (!args.length) print("usage: cat <file>", "err");
        else if (args[0] === "about" || args[0] === "about.txt") print("Backend engineer · Python, Go · London");
        else print(`cat: ${args[0]}: No such file or directory`, "err");
        break;
      case "whoami":
        print("joe");
        break;
      case "weather":
        if (temp) print(`${location} ${temp}°C ${condition} (via breeze)`);
        else print("weather: no data from breeze", "err");
        break;
      case "allcaps":
        document.body.classList.toggle("allcaps");
        break;
      case "sudo":
        print("nice try.", "err");
        break;
      case "rm":
        if (args[0] === "-rf") {
          print("panic: nice try\n\ngoroutine 1 [running]:\nmain.main()", "err");
          break;
        }
      // a plain rm falls through to not found
      default:
        print("command not found: " + name, "err");
    }
  };

  shell.querySelector("form").addEventListener("submit", (e) => {
    e.preventDefault();
    const cmd = input.value.trim();
    input.value = "";
    if (cmd) run(cmd);
  });
}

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
