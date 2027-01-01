/** A part of a line. The classes are those of the other languages, and index.css has their colors. */
export type Token = { text: string; className?: string };

type Rules = readonly (readonly [kind: string, pattern: RegExp])[];

const comment = ["comment", /(?<=^|\s)#.*/] as const;
const strings = ["string", /"(?:\\[^]|[^"\\])*"|'[^']*'/] as const;
const variable = ["typeName", /\$\{[^}]*\}|\$(?:\w+|[@#?*!$])/] as const;
const option = ["number", /(?<=\s)--?[A-Za-z][\w-]*/] as const;

/** A command follows the start of a line, a sign such as | or a word such as "then". Values such as CI=true may come before it. */
const start = String.raw`(?<=(?:(?<!\\\n[ \t]*)^|[|;(!{]|(?<!>)&|\b(?:if|then|else|elif|do|while|exec)\b)[ \t]*(?:\w+=\S*[ \t]+)*)`;
const shell: Rules = [
  comment,
  strings,
  variable,
  ["typeName", /(?<=^|[\s;&(])\w+(?==)/],
  ["keyword", new RegExp(String.raw`${start}(?![\w]+=)[\w./~][\w./~-]*`)],
  ["keyword", /(?<=[\s;])(?:then|else|elif|fi|do|done|esac)\b/],
  option,
];

/**
 * Small formats need no real parser, so this page has only rules for them. At each place, the first rule that fits wins.
 * All of them see the whole code, so they can look at what comes before.
 */
const languages: Readonly<Record<string, Rules>> = {
  bash: shell,
  crontab: [comment, ["number", /(?<=^)(?:[\d*/,-]+[ \t]+){4}[\d*/,-]+/], ["keyword", /(?<=^(?:[\d*/,-]+[ \t]+){5})\S+/], strings, variable, option],
  css: [
    ["comment", /\/\*[^]*?\*\//],
    strings,
    ["keyword", /@[\w-]+/],
    ["propertyName", /(?<=[{;]\s*)[\w-]+(?=\s*:)/],
    ["typeName", /(?<=(?:^|[{}])\s*)[\w.#][^{};@"]*?(?=\s*\{)/],
    ["number", /#[\da-f]{3,8}\b|(?<![\w-])\d[\d.]*(?:%|[a-z]+)?/],
  ],
  checksums: [["number", /(?<=^)[\da-f]{64}\b/]],
  diff: [["string", /(?<=^)\+.*/], ["number", /(?<=^)-.*/]],
  dockerfile: [
    comment,
    strings,
    variable,
    ["keyword", /(?<=^)(?:FROM|ARG|RUN|WORKDIR|COPY|ADD|ENV|USER|EXPOSE|VOLUME|ENTRYPOINT|CMD|LABEL|HEALTHCHECK)\b|(?<=^FROM .*)AS\b/],
    option,
  ],
  gitignore: [comment, ["string", /(?<=^)[^#\s].*/]],
  json: [["typeName", /"(?:\\.|[^"\\])*"(?=\s*:)/], ["string", /"(?:\\.|[^"\\])*"/], ["number", /\b(?:true|false|null)\b|-?\b\d[\d.]*/]],
  nginx: [comment, strings, variable, ["keyword", /(?<=(?:^|[;{}])\s*)[a-z]\w*/], ["number", /(?<=[\s:])\d+\w?\b(?![.\w])/]],
  properties: [["comment", /(?<=^)#.*/], ["typeName", /(?<=^)[\w.-]+(?==)/], ["string", /(?<=^[\w.-]+=).+/]],
  sql: [
    ["comment", /--.*/],
    ["string", /'(?:''|[^'])*'/],
    ["typeName", /\b(?:BIGINT|INTEGER|INT|TEXT|BOOLEAN|TIMESTAMPTZ|BYTEA|DATE)\b/],
    ["keyword", /\b[A-Z]{2,}\b|(?<=^\s*)\\\w+/],
    ["number", /\b\d[\d.]*\b|\$\d+/],
  ],
  yaml: [
    comment,
    ["typeName", /(?<=^[ \t]*(?:- +)*)(?:"[^"\n]*"|'[^'\n]*'|[\w./-]+)(?=:(?:\s|$))/],
    strings,
    variable,
    ["number", /(?<=[:-] +)(?:true|false|null|\d[\d.]*)(?=\s*$|\s+#)/],
  ],
};

const isKnown = (language: string | undefined): language is string => language !== undefined && Object.hasOwn(languages, language);

const compiled = new Map<string, RegExp>();

/** One pattern with a group for each rule. */
function patternOf(language: string): RegExp {
  const known = compiled.get(language);
  if (known) return known;
  const pattern = new RegExp((languages[language] ?? []).map(([, { source }]) => `(${source})`).join("|"), "gm");
  compiled.set(language, pattern);
  return pattern;
}

/** The lines of code in one of the small formats, or undefined for any other language. */
export function simpleLines(code: string, language: string | undefined): Token[][] | undefined {
  if (!isKnown(language)) return undefined;
  const rules = languages[language] ?? [];
  const lines: Token[][] = [[]];
  const add = (text: string, className?: string) => {
    text.split("\n").forEach((part, i) => {
      if (i > 0) lines.push([]);
      if (part) lines.at(-1)?.push(className ? { text: part, className } : { text: part });
    });
  };
  let end = 0;
  for (const match of code.matchAll(patternOf(language))) {
    const [text, ...groups] = match;
    add(code.slice(end, match.index));
    add(text, `tok-${rules[groups.findIndex((group) => group !== undefined)]?.[0]}`);
    end = match.index + text.length;
  }
  add(code.slice(end));
  return lines;
}
