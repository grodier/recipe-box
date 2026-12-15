import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, test } from "vitest";

const TOKENS_FILE = "tokens.css";

// transparent and currentColor are left out: they stay allowed.
const COLOUR_WORDS = `aliceblue antiquewhite aqua aquamarine azure beige bisque black blanchedalmond
blue blueviolet brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson
cyan darkblue darkcyan darkgoldenrod darkgray darkgreen darkgrey darkkhaki darkmagenta darkolivegreen
darkorange darkorchid darkred darksalmon darkseagreen darkslateblue darkslategray darkslategrey
darkturquoise darkviolet deeppink deepskyblue dimgray dimgrey dodgerblue firebrick floralwhite
forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray green greenyellow grey honeydew hotpink
indianred indigo ivory khaki lavender lavenderblush lawngreen lemonchiffon lightblue lightcoral
lightcyan lightgoldenrodyellow lightgray lightgreen lightgrey lightpink lightsalmon lightseagreen
lightskyblue lightslategray lightslategrey lightsteelblue lightyellow lime limegreen linen magenta
maroon mediumaquamarine mediumblue mediumorchid mediumpurple mediumseagreen mediumslateblue
mediumspringgreen mediumturquoise mediumvioletred midnightblue mintcream mistyrose moccasin
navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen
paleturquoise palevioletred papayawhip peru pink plum powderblue purple rebeccapurple red rosybrown
royalblue saddlebrown salmon sandybrown seagreen seashell sienna silver skyblue slateblue slategray
slategrey snow springgreen steelblue tan teal thistle tomato turquoise violet wheat white whitesmoke
yellow yellowgreen
canvas canvastext linktext visitedtext activetext buttonface buttontext buttonborder field fieldtext
highlight highlighttext selecteditem selecteditemtext mark marktext graytext accentcolor
accentcolortext activeborder activecaption appworkspace background buttonhighlight buttonshadow
captiontext inactiveborder inactivecaption inactivecaptiontext infobackground infotext menu menutext
scrollbar threeddarkshadow threedface threedhighlight threedlightshadow threedshadow window
windowframe windowtext`.split(/\s+/);

const HEX = /#[0-9a-f]{3,8}\b/i;
const COLOUR_FUNCTION = /(?<![-\w])(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color)\(/i;
const COLOUR_WORD = new RegExp(`(?<![-\\w])(?:${COLOUR_WORDS.join("|")})(?![-\\w])`, "i");
// Colour words are only colours here and in gradients; elsewhere "field" or "mark" can be a name.
const TAKES_COLOUR =
  /^(?:--.*|color|.*-color|background.*|border.*|outline.*|text-decoration.*|column-rule.*|text-emphasis.*|-webkit-text-stroke.*|fill|stroke|box-shadow|-webkit-box-shadow|text-shadow)$/;
const DARK_MODE = /prefers-color-scheme\s*:\s*dark/i;

// Comments go; url() and quoted strings are emptied, so colours inside inline
// SVG icons and words in font names don't count.
function strip(css: string): string {
  return css
    .replace(/\/\*[\s\S]*?\*\//g, "")
    .replace(/url\((?:"[^"]*"|'[^']*'|[^)]*)\)/gi, "url()")
    .replace(/"[^"]*"|'[^']*'/g, '""');
}

function declarations(css: string): { property: string; value: string }[] {
  return [...css.matchAll(/([-\w]+)\s*:\s*([^;{}]+?)\s*(?=;|})/g)].map((m) => ({
    property: m[1].toLowerCase(),
    value: m[2].replace(/\s*!important$/i, ""),
  }));
}

function tokenNames(tokensCss: string, prefix: string): Set<string> {
  return new Set([...tokensCss.matchAll(new RegExp(`(--${prefix}-[-\\w]+)\\s*:`, "g"))].map((m) => m[1]));
}

function isToken(value: string, names: Set<string>): boolean {
  const m = /^var\((--[-\w]+)\)$/.exec(value.trim());
  return m !== null && names.has(m[1]);
}

function tokenViolations(files: Record<string, string>): string[] {
  const tokensCss = strip(files[TOKENS_FILE] ?? "");
  const shadows = tokenNames(tokensCss, "shadow");
  const tilts = tokenNames(tokensCss, "tilt");
  const problems: string[] = [];

  for (const [file, source] of Object.entries(files)) {
    const css = strip(source);
    if (DARK_MODE.test(css)) {
      problems.push(`${file}: has a prefers-color-scheme: dark rule; the look is light only for now`);
    }
    if (file === TOKENS_FILE) continue;

    for (const { property, value } of declarations(css)) {
      const at = `${file}: "${property}: ${value}"`;
      if (/^--(?:shadow|tilt|lift)-/.test(property)) {
        problems.push(`${at} redefines a token; shadow, lift and tilt tokens live only in ${TOKENS_FILE}`);
      }
      if (
        HEX.test(value) ||
        COLOUR_FUNCTION.test(value) ||
        ((TAKES_COLOUR.test(property) || /gradient\(/i.test(value)) && COLOUR_WORD.test(value))
      ) {
        problems.push(`${at} writes a raw colour; use a colour token from ${TOKENS_FILE}`);
      }
      if (/^(?:-webkit-)?box-shadow$/.test(property) && value !== "none" && !isToken(value, shadows)) {
        problems.push(`${at} isn't a shadow token; use var(--shadow-…) from ${TOKENS_FILE} or none`);
      }
      if (property === "text-shadow" && value !== "none") {
        problems.push(`${at} isn't allowed; the only shadows are the var(--shadow-…) tokens, on box-shadow`);
      }
      if (/(?<![-\w])drop-shadow\(/i.test(value)) {
        problems.push(`${at} isn't allowed; the only shadows are the var(--shadow-…) tokens, on box-shadow`);
      }
      // rotate takes an axis before or after the angle; only the angle is a tilt.
      const rotateWords = value.split(/\s+/).filter((word) => !/^(?:x|y|z|-?[\d.]+)$/i.test(word));
      if (property === "rotate" && value !== "none" && !(rotateWords.length === 1 && isToken(rotateWords[0], tilts))) {
        problems.push(`${at} isn't a tilt token; use var(--tilt-…) from ${TOKENS_FILE}`);
      }
      if (/(?<![-\w])(?:skew[xy]?|matrix(?:3d)?)\(/i.test(value)) {
        problems.push(`${at} bends the grid; the only angles are the var(--tilt-…) tokens, on rotate`);
      }
      for (const [, args] of value.matchAll(/(?<![-\w])rotate(?:x|y|z|3d)?\(([^()]*(?:\([^()]*\)[^()]*)*)\)/gi)) {
        // rotate3d(x, y, z, angle): only the angle is a tilt.
        const angle = args.split(",").at(-1)?.trim() ?? "";
        if (!isToken(angle, tilts)) {
          problems.push(`${at} rotates by "${angle}", which isn't a tilt token; use var(--tilt-…) from ${TOKENS_FILE}`);
        }
      }
    }
  }
  return problems;
}

const stylesheets = Object.fromEntries(
  readdirSync(import.meta.dirname, { recursive: true, encoding: "utf8" })
    .filter((file) => file.endsWith(".css"))
    .map((file) => [file, readFileSync(join(import.meta.dirname, file), "utf8")]),
);

test("every stylesheet keeps to the token rules", () => {
  expect(Object.keys(stylesheets)).toContain(TOKENS_FILE);
  for (const [file, css] of Object.entries(stylesheets)) {
    expect(css.trim(), `${file} reads as empty`).not.toBe("");
  }
  expect(tokenViolations(stylesheets)).toEqual([]);
});

describe("tokenViolations", () => {
  const tokens = `:root { --bg: #efe6d2; --shadow-plate: 3px 3px 0 #1f2731; --shadow-pressed: none;
    --tilt-1: -1.5deg; }`;
  const check = (css: string) => tokenViolations({ [TOKENS_FILE]: tokens, "page.css": css });

  test("lets the tokens file write raw values", () => {
    expect(check("")).toEqual([]);
  });

  test("allows tokens and the colour keywords", () => {
    expect(
      check(`#space-name { color: var(--bg); border: 2px solid currentColor; background: transparent;
        box-shadow: var(--shadow-plate); rotate: var(--tilt-1); font-family: "Rose Red", sans-serif; }
        a:hover { box-shadow: var(--shadow-pressed) !important; transform: rotate(var(--tilt-1)); }
        .icon { background: url("data:image/svg+xml,%3Csvg fill='%23fff'%3E") }
        .flat { box-shadow: none; rotate: none; text-shadow: none; }`),
    ).toEqual([]);
  });

  test("names the file and the token rule for a raw hex colour", () => {
    expect(check("body { color: #fff; }")).toEqual([
      `page.css: "color: #fff" writes a raw colour; use a colour token from tokens.css`,
    ]);
  });

  test.each([
    "rgb(0 0 0)",
    "rgba(0,0,0,.5)",
    "hsl(10 50% 50%)",
    "oklch(70% 0.1 200)",
    "white",
    "Tomato",
    "1px solid red",
  ])("rejects the raw colour %s", (value) => {
    expect(check(`p { color: ${value}; }`)).toEqual([
      `page.css: "color: ${value}" writes a raw colour; use a colour token from tokens.css`,
    ]);
  });

  test("ignores colour words inside token and class names", () => {
    expect(check(".red-box { color: var(--bg); }")).toEqual([]);
  });

  test.each(["2px 2px 0 var(--bg)", "var(--shadow-nope)", "var(--shadow-plate), var(--shadow-pressed)"])(
    "rejects the shadow %s",
    (value) => {
      expect(check(`.card { box-shadow: ${value}; }`)).toEqual([
        `page.css: "box-shadow: ${value}" isn't a shadow token; use var(--shadow-…) from tokens.css or none`,
      ]);
    },
  );

  test("rejects a rotate that isn't a tilt token", () => {
    expect(check(".photo { rotate: 2deg; transform: translateY(1px) rotate(-3deg); }")).toEqual([
      `page.css: "rotate: 2deg" isn't a tilt token; use var(--tilt-…) from tokens.css`,
      `page.css: "transform: translateY(1px) rotate(-3deg)" rotates by "-3deg", which isn't a tilt token; use var(--tilt-…) from tokens.css`,
    ]);
  });

  test.each(["--shadow-plate", "--lift-plate", "--tilt-1"])("rejects %s redefined outside the tokens file", (name) => {
    expect(check(`.card { ${name}: 5px; }`)).toEqual([
      `page.css: "${name}: 5px" redefines a token; shadow, lift and tilt tokens live only in tokens.css`,
    ]);
  });

  test("rejects a prefixed shadow", () => {
    expect(check(".a { -webkit-box-shadow: 1px 1px 0 var(--bg); }")).toEqual([
      `page.css: "-webkit-box-shadow: 1px 1px 0 var(--bg)" isn't a shadow token; use var(--shadow-…) from tokens.css or none`,
    ]);
  });

  test.each(["rotateX(10deg)", "rotateY(10deg)", "rotateZ(10deg)", "rotate3d(0, 0, 1, 10deg)"])("rejects %s", (fn) => {
    expect(check(`.a { transform: ${fn}; }`)).toEqual([
      `page.css: "transform: ${fn}" rotates by "10deg", which isn't a tilt token; use var(--tilt-…) from tokens.css`,
    ]);
  });

  test.each(["z var(--tilt-1)", "var(--tilt-1) z", "0 0 1 var(--tilt-1)"])("allows rotate: %s", (value) => {
    expect(check(`.a { rotate: ${value}; }`)).toEqual([]);
  });

  test.each(["mask-image", "list-style-image", "content", "border-image-source"])(
    "rejects a colour word inside a gradient in %s",
    (property) => {
      expect(check(`.a { ${property}: linear-gradient(black, transparent); }`)).toEqual([
        `page.css: "${property}: linear-gradient(black, transparent)" writes a raw colour; use a colour token from tokens.css`,
      ]);
    },
  );

  test.each([
    "grid-area: field",
    "animation: highlight 1s",
    "view-transition-name: mark",
    "content: counter(mark)",
    "list-style: highlight inside",
  ])("allows the colour word as a name in %s", (decl) => {
    expect(check(`.a { ${decl}; }`)).toEqual([]);
  });

  test.each(["Canvas", "LinkText", "AccentColor", "WindowText"])("rejects the system colour %s", (value) => {
    expect(check(`p { color: ${value}; }`)).toEqual([
      `page.css: "color: ${value}" writes a raw colour; use a colour token from tokens.css`,
    ]);
  });

  test.each(["text-shadow: 1px 1px 0 var(--bg)", "filter: drop-shadow(var(--shadow-plate))"])(
    "rejects the shadow in %s",
    (decl) => {
      expect(check(`p { ${decl}; }`)).toEqual([
        `page.css: "${decl}" isn't allowed; the only shadows are the var(--shadow-…) tokens, on box-shadow`,
      ]);
    },
  );

  test.each(["skew(5deg)", "skewX(5deg)", "matrix(1, 0.1, 0, 1, 0, 0)"])("rejects %s", (fn) => {
    expect(check(`.a { transform: ${fn}; }`)).toEqual([
      `page.css: "transform: ${fn}" bends the grid; the only angles are the var(--tilt-…) tokens, on rotate`,
    ]);
  });

  test("allows rotate3d by a tilt token", () => {
    expect(check(".a { transform: rotate3d(0, 0, 1, var(--tilt-1)); }")).toEqual([]);
  });

  test("rejects a raw colour in a custom property outside the tokens file", () => {
    expect(check(".card { --edge: #000; }")).toEqual([
      `page.css: "--edge: #000" writes a raw colour; use a colour token from tokens.css`,
    ]);
  });

  test("rejects a dark-mode rule in any stylesheet, the tokens file included", () => {
    const dark = "@media (prefers-color-scheme: dark) { body { color: var(--bg); } }";
    expect(tokenViolations({ [TOKENS_FILE]: tokens + dark, "page.css": dark })).toEqual([
      "tokens.css: has a prefers-color-scheme: dark rule; the look is light only for now",
      "page.css: has a prefers-color-scheme: dark rule; the look is light only for now",
    ]);
  });
});
