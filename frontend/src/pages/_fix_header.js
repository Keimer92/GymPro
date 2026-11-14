const fs = require("fs");
const p = "PaymentsPage.svelte";
let lines = fs.readFileSync(p, "utf8").split("\n");
// Remove lines 1829..1966 (1-indexed) -> indices 1828..1965
lines.splice(1828, 1966 - 1829 + 1);
// Insert title right after the <header> line (which was line 1828, index 1827)
lines.splice(1827, 0, '        <h1 class="text-xl font-bold text-white whitespace-nowrap hidden xl:block">Pagos</h1>');
fs.writeFileSync(p, lines.join("\n"));
console.log("done, total lines:", lines.length);
