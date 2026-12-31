const AROUND = 2;

type Line = { mark: " " | "+" | "-"; text: string };

/**
 * The lines that differ between two versions of a file, with two lines around
 * them. Each line starts with "+", "-" or a space. A line with "@" stands for a
 * gap, and names the function that the next lines belong to, if there is one.
 */
export function changedLines(before: string, after: string): string {
  const all = compare(split(before), split(after));
  const isShown = all.map((_, i) => all.slice(Math.max(0, i - AROUND), i + AROUND + 1).some(({ mark }) => mark !== " "));
  let result = "";
  let hasStarted = false;
  all.forEach(({ mark, text }, i) => {
    if (!isShown[i]) return;
    if (hasStarted && !isShown[i - 1]) result += `@${/^\s/.test(text) ? surrounding(all, i) : ""}\n`;
    hasStarted = true;
    result += `${mark}${text}\n`;
  });
  return result;
}

const split = (text: string) => (text === "" ? [] : text.replace(/\n$/, "").split("\n"));

/** The last line before this one that starts a block, such as "func main() {". */
const surrounding = (all: Line[], index: number) => all.slice(0, index).findLast(({ mark, text }) => mark !== "-" && /^[a-z<]/.test(text))?.text ?? "";

/** Finds the longest common lines. The files are short, so a table is fast enough. */
function compare(before: string[], after: string[]): Line[] {
  const common = Array.from({ length: before.length + 1 }, () => new Array<number>(after.length + 1).fill(0));
  const at = (i: number, j: number) => common[i]?.[j] ?? 0;
  for (let i = before.length - 1; i >= 0; i--) {
    for (let j = after.length - 1; j >= 0; j--) {
      (common[i] as number[])[j] = before[i] === after[j] ? at(i + 1, j + 1) + 1 : Math.max(at(i + 1, j), at(i, j + 1));
    }
  }
  const lines: Line[] = [];
  let i = 0;
  let j = 0;
  while (i < before.length || j < after.length) {
    if (i < before.length && j < after.length && before[i] === after[j]) {
      lines.push({ mark: " ", text: before[i] ?? "" });
      i++;
      j++;
    } else if (i < before.length && (j === after.length || at(i + 1, j) >= at(i, j + 1))) {
      lines.push({ mark: "-", text: before[i++] ?? "" });
    } else {
      lines.push({ mark: "+", text: after[j++] ?? "" });
    }
  }
  return lines;
}
