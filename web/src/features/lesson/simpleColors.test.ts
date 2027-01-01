import { describe, expect, it } from "vitest";
import { simpleLines, type Token } from "./simpleColors";

/** What has a color, as "text → class" without "tok-". */
function colored(code: string, language: string) {
  const lines = simpleLines(code, language) ?? [];
  expect(lines.map((line) => line.map(({ text }) => text).join("")).join("\n"), "the text stays the same").toBe(code);
  return lines.flat().filter((token): token is Required<Token> => token.className !== undefined).map(({ text, className }) => `${text} → ${className.replace("tok-", "")}`);
}

describe("simpleLines", () => {
  it("colors commands, options, values and comments of a terminal", () => {
    expect(colored("go test -run 'TestCost$/medium' ./... # fast", "bash")).toEqual(["go → keyword", "-run → number", "'TestCost$/medium' → string", "# fast → comment"]);
    expect(colored("CI=true go test ./shop && cd app | grep x", "bash")).toEqual(["CI → typeName", "go → keyword", "cd → keyword", "grep → keyword"]);
    expect(colored('curl -d "a b" \\\n  http://localhost:4000/#top\n./shop', "bash")).toEqual(["curl → keyword", "-d → number", '"a b" → string', "./shop → keyword"]);
  });

  it("colors scripts", () => {
    expect(colored('to=~/x/$(date -u)\nif ! curl "$to"; then exit 1; fi', "bash")).toEqual([
      "to → typeName", "date → keyword", "-u → number", "if → keyword", "curl → keyword", '"$to" → string', "then → keyword", "exit → keyword", "fi → keyword",
    ]);
    expect(colored("echo ${DOMAIN} $1", "bash")).toEqual(["echo → keyword", "${DOMAIN} → typeName", "$1 → typeName"]);
  });

  it("knows that 2>&1 has no command", () => {
    expect(colored("id x > /dev/null 2>&1 || ls & pwd", "bash")).toEqual(["id → keyword", "ls → keyword", "pwd → keyword"]);
  });

  it("keeps a text over several lines in one color", () => {
    expect(simpleLines("curl -d '{\n}' x", "bash")).toEqual([
      [{ text: "curl", className: "tok-keyword" }, { text: " " }, { text: "-d", className: "tok-number" }, { text: " " }, { text: "'{", className: "tok-string" }],
      [{ text: "}'", className: "tok-string" }, { text: " x" }],
    ]);
  });

  it.each([
    ["sql", "SELECT id FROM users WHERE name = 'O''Neil' LIMIT 10; -- one", ["SELECT → keyword", "FROM → keyword", "WHERE → keyword", "'O''Neil' → string", "LIMIT → keyword", "10 → number", "-- one → comment"]],
    ["yaml", 'services:\n  - image: postgres:18 # db\n    "on": true\n    port: "80"', ["services → typeName", "image → typeName", "# db → comment", '"on" → typeName', "true → number", "port → typeName", '"80" → string']],
    ["json", '{"id": 7, "ok": true, "a": "b: c"}', ['"id" → typeName', "7 → number", '"ok" → typeName', "true → number", '"a" → typeName', '"b: c" → string']],
    ["dockerfile", "# x\nFROM go AS build\nCOPY --from=build /a $B", ["# x → comment", "FROM → keyword", "AS → keyword", "COPY → keyword", "--from → number", "$B → typeName"]],
    ["properties", "# x\nA_B=http://x#y", ["# x → comment", "A_B → typeName", "http://x#y → string"]],
    ["gitignore", "# x\n/tmp*", ["# x → comment", "/tmp* → string"]],
    ["nginx", "listen 80; # x\nserver { root /a; }\nreturn 301 https://$host;", ["listen → keyword", "80 → number", "# x → comment", "server → keyword", "root → keyword", "return → keyword", "301 → number", "$host → typeName"]],
    ["css", '/* x */\n@import "a";\nh1 { color: #fff; margin: 2rem; }', ["/* x */ → comment", "@import → keyword", '"a" → string', "h1 → typeName", "color → propertyName", "#fff → number", "margin → propertyName", "2rem → number"]],
    ["crontab", "17 3 * * * bash ~/a.sh", ["17 3 * * * → number", "bash → keyword"]],
    ["diff", "  a\n- b\n+ c", ["- b → number", "+ c → string"]],
    ["checksums", `${"a1".repeat(32)}  file`, [`${"a1".repeat(32)} → number`]],
  ])("colors %s", (language, code, expected) => {
    expect(colored(code, language)).toEqual(expected);
  });

  it("doesn't know other languages", () => {
    expect(simpleLines("x", "text")).toBeUndefined();
    expect(simpleLines("x", undefined)).toBeUndefined();
  });
});
