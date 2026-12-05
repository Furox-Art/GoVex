const vscode = require("vscode");
const { spawn } = require("child_process");
const crypto = require("crypto");
const fs = require("fs");
const os = require("os");
const path = require("path");

let proc = null;
let diagCollection = null;
let nextId = 1;
const pending = new Map();
let readBuf = Buffer.alloc(0);

// Virtual document store for VS Code's native HTML and CSS language servers
const virtualContents = new Map();
const virtualChanged = new vscode.EventEmitter();
const tempJSFiles = new Set();

function findGoxBinary() {
  const candidates = ["gox", "/usr/local/bin/gox"];
  for (const c of candidates) {
    if (c === "gox" || fs.existsSync(c)) return c;
  }
  return "gox";
}

function sendRPC(msg) {
  if (!proc || !proc.stdin || proc.stdin.destroyed) return;
  const body = Buffer.from(JSON.stringify(msg), "utf8");
  const header = Buffer.from(`Content-Length: ${body.length}\r\n\r\n`, "utf8");
  proc.stdin.write(Buffer.concat([header, body]));
}

function sendRequest(method, params) {
  const id = nextId++;
  return new Promise((resolve) => {
    const timer = setTimeout(() => {
      pending.delete(id);
      resolve(null);
    }, 6000);
    pending.set(id, (res) => {
      clearTimeout(timer);
      resolve(res);
    });
    sendRPC({ jsonrpc: "2.0", id, method, params });
  });
}

function sendNotification(method, params) {
  sendRPC({ jsonrpc: "2.0", method, params });
}

function handleData(chunk) {
  readBuf = Buffer.concat([readBuf, chunk]);
  while (true) {
    const sep = readBuf.indexOf("\r\n\r\n");
    if (sep === -1) return;
    const headerStr = readBuf.slice(0, sep).toString("utf8");
    const match = headerStr.match(/Content-Length:\s*(\d+)/i);
    if (!match) {
      readBuf = readBuf.slice(sep + 4);
      continue;
    }
    const len = parseInt(match[1], 10);
    if (readBuf.length < sep + 4 + len) return;

    const bodyStr = readBuf.slice(sep + 4, sep + 4 + len).toString("utf8");
    readBuf = readBuf.slice(sep + 4 + len);

    let msg;
    try {
      msg = JSON.parse(bodyStr);
    } catch {
      continue;
    }

    if (msg.id !== undefined && pending.has(msg.id)) {
      const cb = pending.get(msg.id);
      pending.delete(msg.id);
      cb(msg.result);
    } else if (msg.method === "textDocument/publishDiagnostics" && msg.params) {
      applyDiagnostics(msg.params.uri, msg.params.diagnostics || []);
    }
  }
}

function applyDiagnostics(uriStr, items) {
  if (!diagCollection) return;
  const uri = vscode.Uri.parse(uriStr);
  const diags = items.map((d) => {
    const start = new vscode.Position(d.range.start.line, d.range.start.character);
    const end = new vscode.Position(d.range.end.line, d.range.end.character);
    const sev =
      d.severity === 2
        ? vscode.DiagnosticSeverity.Warning
        : vscode.DiagnosticSeverity.Error;
    const diag = new vscode.Diagnostic(new vscode.Range(start, end), d.message, sev);
    diag.code = d.code;
    diag.source = d.source || "vex";
    return diag;
  });
  diagCollection.set(uri, diags);
}

function startServer() {
  const bin = findGoxBinary();
  try {
    proc = spawn(bin, ["lsp"], { stdio: ["pipe", "pipe", "ignore"] });
  } catch {
    return;
  }
  proc.on("error", () => {
    proc = null;
  });
  proc.stdout.on("data", handleData);
  sendRequest("initialize", { capabilities: {} });
}

// --- Embedded Language Zone Detection & Virtual Document Masking ---

function maskKeepRanges(text, ranges) {
  const chars = Array.from(text, (ch) => (ch === "\n" || ch === "\r" ? ch : " "));
  for (const [start, end] of ranges) {
    for (let i = start; i < end && i < text.length; i++) {
      chars[i] = text[i];
    }
  }
  return chars.join("");
}

function buildMaskedHTML(text, htmlRanges, goBlockRanges, jsRanges) {
  const chars = Array.from(text, (ch) => (ch === "\n" || ch === "\r" ? ch : " "));
  for (const [start, end] of htmlRanges) {
    for (let i = start; i < end && i < text.length; i++) {
      chars[i] = text[i];
    }
  }
  // Blank out `@js(...)` regions inside HTML attributes so HTML parser stays clean
  for (const [start, end] of jsRanges) {
    const s = Math.max(0, start - 4);
    for (let i = s; i <= end && i < text.length; i++) {
      if (chars[i] !== "\n" && chars[i] !== "\r") chars[i] = " ";
    }
  }
  // Blank out Go statements inside `@go(...)` while preserving JSX `<tag>...</tag>` lines
  for (const [start, end] of goBlockRanges) {
    let i = start;
    while (i < end && i < text.length) {
      let lineEnd = text.indexOf("\n", i);
      if (lineEnd === -1 || lineEnd > end) lineEnd = end;
      const lineStr = text.slice(i, lineEnd);
      if (!lineStr.trimStart().startsWith("<")) {
        for (let k = i; k < lineEnd; k++) {
          if (chars[k] !== "\n" && chars[k] !== "\r") chars[k] = " ";
        }
      }
      i = lineEnd + 1;
    }
  }
  return chars.join("");
}

function buildMaskedJS(text, jsRanges) {
  const chars = Array.from(text, (ch) => (ch === "\n" || ch === "\r" ? ch : " "));
  for (const [start, end] of jsRanges) {
    for (let i = start; i < end && i < text.length; i++) {
      chars[i] = text[i];
    }
    // Replace `$var` / `$err.Error()` inside JS range with same-length valid JS identifier
    const slice = text.slice(start, end);
    const dollarRe = /\$([a-zA-Z_][a-zA-Z0-9_]*(?:\.[a-zA-Z_][a-zA-Z0-9_]*)*(?:\(\))?)/g;
    let m;
    while ((m = dollarRe.exec(slice)) !== null) {
      const absStart = start + m.index;
      for (let k = 0; k < m[0].length; k++) {
        const c = m[0][k];
        chars[absStart + k] = /[a-zA-Z0-9_]/.test(c) ? c : "_";
      }
    }
    if (end < chars.length && chars[end] === " ") {
      chars[end] = ";";
    }
  }
  return chars.join("");
}

function findMatchingParen(text, openIdx) {
  let depth = 1;
  let inStr = null;
  for (let i = openIdx + 1; i < text.length; i++) {
    const ch = text[i];
    if (inStr) {
      if (ch === "\\" && inStr !== "`") {
        i++;
        continue;
      }
      if (ch === inStr) inStr = null;
      continue;
    }
    if (ch === '"' || ch === "'" || ch === "`") {
      inStr = ch;
      continue;
    }
    if (ch === "(") depth++;
    else if (ch === ")") {
      depth--;
      if (depth === 0) return i;
    }
  }
  return text.length;
}

function extractZones(text) {
  const cssRanges = [];
  const jsRanges = [];
  const goBlockRanges = [];
  const htmlRanges = [];

  // 1. @style(...)
  const styleRe = /@style\s*\(/g;
  let m;
  while ((m = styleRe.exec(text)) !== null) {
    const openIdx = m.index + m[0].length - 1;
    const closeIdx = findMatchingParen(text, openIdx);
    cssRanges.push([openIdx + 1, closeIdx]);
  }

  // 2. @js(...) and @js[Type](...)
  const jsRe = /@js(?:\[[^\]]*\])?\s*\(/g;
  while ((m = jsRe.exec(text)) !== null) {
    const openIdx = m.index + m[0].length - 1;
    const closeIdx = findMatchingParen(text, openIdx);
    jsRanges.push([openIdx + 1, closeIdx]);
  }

  // 3. @go(...) inside HTML
  const goRe = /@go\s*\(/g;
  while ((m = goRe.exec(text)) !== null) {
    const openIdx = m.index + m[0].length - 1;
    const closeIdx = findMatchingParen(text, openIdx);
    goBlockRanges.push([openIdx + 1, closeIdx]);
  }

  // 4. return (...) HTML views
  const retRe = /\breturn\s*\(/g;
  while ((m = retRe.exec(text)) !== null) {
    const openIdx = m.index + m[0].length - 1;
    const closeIdx = findMatchingParen(text, openIdx);
    htmlRanges.push([openIdx + 1, closeIdx]);
  }

  return { cssRanges, jsRanges, goBlockRanges, htmlRanges };
}

function findEnclosingRange(offset, ranges) {
  for (const r of ranges) {
    if (offset >= r[0] && offset <= r[1]) return r;
  }
  return null;
}

function hasUnclosedBraceInSlice(slice) {
  let depth = 0;
  let inStr = null;
  for (let i = 0; i < slice.length; i++) {
    const ch = slice[i];
    if (inStr) {
      if (ch === "\\" && inStr !== "`") {
        i++;
        continue;
      }
      if (ch === inStr) inStr = null;
      continue;
    }
    if (ch === '"' || ch === "'" || ch === "`") {
      inStr = ch;
      continue;
    }
    if (ch === "{") depth++;
    else if (ch === "}" && depth > 0) depth--;
  }
  return depth > 0;
}

function detectCursorZone(text, offset) {
  const zones = extractZones(text);
  const { cssRanges, jsRanges, goBlockRanges, htmlRanges } = zones;

  if (findEnclosingRange(offset, cssRanges)) {
    return { zone: "css", ...zones };
  }
  if (findEnclosingRange(offset, jsRanges)) {
    return { zone: "js", ...zones };
  }

  const enclosingHTML = findEnclosingRange(offset, htmlRanges);
  if (enclosingHTML) {
    const enclosingGo = findEnclosingRange(offset, goBlockRanges);
    if (enclosingGo) {
      const goBefore = text.slice(enclosingGo[0], offset);
      // Inside a JSX element `<tag ...>` within `@go(...)`
      const lastLt = goBefore.lastIndexOf("<");
      const lastGt = goBefore.lastIndexOf(">");
      if (lastLt > lastGt) {
        return { zone: "html", ...zones };
      }
      // Inside a JSX line `{expr}` interpolation vs Go statement
      const lineStart = text.lastIndexOf("\n", offset - 1) + 1;
      const lineBefore = text.slice(lineStart, offset);
      if (lineBefore.trimStart().startsWith("<")) {
        if (hasUnclosedBraceInSlice(lineBefore)) {
          return { zone: "go", ...zones };
        }
        return { zone: "html", ...zones };
      }
      return { zone: "go", ...zones };
    }

    // Slice ONLY from the start of the enclosing `return (` HTML block, not file offset 0!
    const htmlBefore = text.slice(enclosingHTML[0], offset);
    if (hasUnclosedBraceInSlice(htmlBefore)) {
      return { zone: "go", ...zones };
    }
    return { zone: "html", ...zones };
  }

  return { zone: "go", ...zones };
}

async function openVirtualDoc(doc, ext, langId, maskedText) {
  const vUri = vscode.Uri.parse(
    `gox-embedded://${ext}/${encodeURIComponent(doc.uri.path)}.${ext}`
  );
  virtualContents.set(vUri.toString(), maskedText);
  virtualChanged.fire(vUri);
  let vDoc = await vscode.workspace.openTextDocument(vUri);
  if (vDoc.languageId !== langId) {
    vDoc = await vscode.languages.setTextDocumentLanguage(vDoc, langId);
  }
  return vDoc.uri;
}

async function forwardVirtualCompletion(doc, pos, ext, langId, maskedText, triggerChar) {
  try {
    const targetUri = await openVirtualDoc(doc, ext, langId, maskedText);
    const res = await vscode.commands.executeCommand(
      "vscode.executeCompletionItemProvider",
      targetUri,
      pos,
      triggerChar
    );
    if (!res) return [];
    return Array.isArray(res) ? res : res.items || [];
  } catch {
    return [];
  }
}

async function forwardVirtualHover(doc, pos, ext, langId, maskedText) {
  try {
    const targetUri = await openVirtualDoc(doc, ext, langId, maskedText);
    const res = await vscode.commands.executeCommand(
      "vscode.executeHoverProvider",
      targetUri,
      pos
    );
    if (Array.isArray(res) && res.length > 0) return res[0];
    return null;
  } catch {
    return null;
  }
}

// TypeScript's JS language server (`tsserver`) requires a real `file://` URI on disk
function writeTempJSFile(doc, jsText) {
  const tmpDir = path.join(os.tmpdir(), "gox-lsp-js");
  fs.mkdirSync(tmpDir, { recursive: true });
  const hash = crypto.createHash("sha1").update(doc.uri.path).digest("hex").slice(0, 12);
  const tmpPath = path.join(tmpDir, `${hash}.js`);
  fs.writeFileSync(tmpPath, jsText, "utf8");
  tempJSFiles.add(tmpPath);
  return vscode.Uri.file(tmpPath);
}

async function forwardJSCompletion(doc, pos, jsRanges, triggerChar) {
  try {
    const jsText = buildMaskedJS(doc.getText(), jsRanges);
    const jsUri = writeTempJSFile(doc, jsText);
    await vscode.workspace.openTextDocument(jsUri);
    const res = await vscode.commands.executeCommand(
      "vscode.executeCompletionItemProvider",
      jsUri,
      pos,
      triggerChar
    );
    if (!res) return [];
    return Array.isArray(res) ? res : res.items || [];
  } catch {
    return [];
  }
}

async function forwardJSHover(doc, pos, jsRanges) {
  try {
    const jsText = buildMaskedJS(doc.getText(), jsRanges);
    const jsUri = writeTempJSFile(doc, jsText);
    await vscode.workspace.openTextDocument(jsUri);
    const res = await vscode.commands.executeCommand(
      "vscode.executeHoverProvider",
      jsUri,
      pos
    );
    if (Array.isArray(res) && res.length > 0) return res[0];
    return null;
  } catch {
    return null;
  }
}

const lspKindMap = {
  1: vscode.CompletionItemKind.Text,
  2: vscode.CompletionItemKind.Method,
  3: vscode.CompletionItemKind.Function,
  4: vscode.CompletionItemKind.Constructor,
  5: vscode.CompletionItemKind.Field,
  6: vscode.CompletionItemKind.Variable,
  7: vscode.CompletionItemKind.Class,
  8: vscode.CompletionItemKind.Interface,
  9: vscode.CompletionItemKind.Module,
  10: vscode.CompletionItemKind.Property,
  11: vscode.CompletionItemKind.Unit,
  12: vscode.CompletionItemKind.Value,
  13: vscode.CompletionItemKind.Enum,
  14: vscode.CompletionItemKind.Keyword,
  15: vscode.CompletionItemKind.Snippet,
  16: vscode.CompletionItemKind.Color,
  17: vscode.CompletionItemKind.File,
  18: vscode.CompletionItemKind.Reference,
  20: vscode.CompletionItemKind.EnumMember,
  21: vscode.CompletionItemKind.Constant,
  22: vscode.CompletionItemKind.Struct,
  24: vscode.CompletionItemKind.Operator,
  25: vscode.CompletionItemKind.TypeParameter,
};

function toVSCodeCompletionItem(it) {
  const ci = new vscode.CompletionItem(it.label);
  ci.detail = it.detail;
  if (it.documentation) {
    ci.documentation = new vscode.MarkdownString(it.documentation);
  }
  if (it.filterText) ci.filterText = it.filterText;
  if (it.sortText) ci.sortText = it.sortText;
  if (it.insertText) {
    ci.insertText =
      it.insertTextFormat === 2
        ? new vscode.SnippetString(it.insertText)
        : it.insertText;
  }
  if (it.kind && lspKindMap[it.kind] !== undefined) {
    ci.kind = lspKindMap[it.kind];
  }
  return ci;
}

function activate(context) {
  diagCollection = vscode.languages.createDiagnosticCollection("gox");
  context.subscriptions.push(diagCollection);

  // Register virtual document provider for native HTML and CSS completion/hover forwarding
  context.subscriptions.push(
    vscode.workspace.registerTextDocumentContentProvider("gox-embedded", {
      onDidChange: virtualChanged.event,
      provideTextDocumentContent(uri) {
        return virtualContents.get(uri.toString()) || "";
      },
    })
  );

  startServer();

  const syncOpen = (doc) => {
    if (doc.languageId !== "gox") return;
    sendNotification("textDocument/didOpen", {
      textDocument: { uri: doc.uri.toString(), text: doc.getText() },
    });
  };

  vscode.workspace.textDocuments.forEach(syncOpen);

  context.subscriptions.push(
    vscode.workspace.onDidOpenTextDocument(syncOpen),
    vscode.workspace.onDidChangeTextDocument((ev) => {
      if (ev.document.languageId !== "gox") return;
      sendNotification("textDocument/didChange", {
        textDocument: { uri: ev.document.uri.toString() },
        contentChanges: [{ text: ev.document.getText() }],
      });
    }),
    vscode.workspace.onDidSaveTextDocument((doc) => {
      if (doc.languageId !== "gox") return;
      sendNotification("textDocument/didSave", {
        textDocument: { uri: doc.uri.toString() },
      });
    }),
    vscode.languages.registerCompletionItemProvider(
      "gox",
      {
        async provideCompletionItems(doc, pos, _token, ctx) {
          const text = doc.getText();
          const offset = doc.offsetAt(pos);
          const triggerChar = ctx ? ctx.triggerCharacter : undefined;
          const info = detectCursorZone(text, offset);
          const { zone, cssRanges, jsRanges, goBlockRanges, htmlRanges } = info;

          const results = [];

          if (zone === "css") {
            const masked = maskKeepRanges(text, cssRanges);
            results.push(
              ...(await forwardVirtualCompletion(doc, pos, "css", "css", masked, triggerChar))
            );
          } else if (zone === "js") {
            results.push(
              ...(await forwardJSCompletion(doc, pos, jsRanges, triggerChar))
            );
          } else if (zone === "html") {
            const masked = buildMaskedHTML(text, htmlRanges, goBlockRanges, jsRanges);
            results.push(
              ...(await forwardVirtualCompletion(doc, pos, "html", "html", masked, triggerChar))
            );
          }

          // Query `gox lsp` (proxies `gopls` for Go zone + GoX directives/from-imports)
          if (zone === "go" || doc.lineAt(pos.line).text.slice(0, pos.character).includes("@")) {
            const res = await sendRequest("textDocument/completion", {
              textDocument: { uri: doc.uri.toString() },
              position: { line: pos.line, character: pos.character },
            });
            if (res && Array.isArray(res.items)) {
              for (const it of res.items) {
                results.push(toVSCodeCompletionItem(it));
              }
            }
          }

          return results;
        },
      },
      "@",
      '"',
      "{",
      ".",
      "<",
      " ",
      ":"
    ),
    vscode.languages.registerHoverProvider("gox", {
      async provideHover(doc, pos) {
        const text = doc.getText();
        const offset = doc.offsetAt(pos);
        const { zone, cssRanges, jsRanges, goBlockRanges, htmlRanges } = detectCursorZone(
          text,
          offset
        );

        if (zone === "css") {
          return forwardVirtualHover(doc, pos, "css", "css", maskKeepRanges(text, cssRanges));
        }
        if (zone === "html") {
          return forwardVirtualHover(
            doc,
            pos,
            "html",
            "html",
            buildMaskedHTML(text, htmlRanges, goBlockRanges, jsRanges)
          );
        }
        if (zone === "js") {
          return forwardJSHover(doc, pos, jsRanges);
        }

        const res = await sendRequest("textDocument/hover", {
          textDocument: { uri: doc.uri.toString() },
          position: { line: pos.line, character: pos.character },
        });
        if (!res || !res.contents) return null;
        let md = "";
        if (typeof res.contents === "string") {
          md = res.contents;
        } else if (res.contents.value) {
          md = res.contents.value;
        } else if (Array.isArray(res.contents)) {
          md = res.contents
            .map((c) => (typeof c === "string" ? c : c.value || ""))
            .join("\n\n");
        }
        if (!md) return null;
        return new vscode.Hover(new vscode.MarkdownString(md));
      },
    }),
    vscode.languages.registerDefinitionProvider("gox", {
      async provideDefinition(doc, pos) {
        const res = await sendRequest("textDocument/definition", {
          textDocument: { uri: doc.uri.toString() },
          position: { line: pos.line, character: pos.character },
        });
        if (!res) return null;
        const locs = Array.isArray(res) ? res : [res];
        return locs
          .filter((l) => l && l.uri && l.range)
          .map(
            (l) =>
              new vscode.Location(
                vscode.Uri.parse(l.uri),
                new vscode.Range(
                  new vscode.Position(l.range.start.line, l.range.start.character),
                  new vscode.Position(l.range.end.line, l.range.end.character)
                )
              )
          );
      },
    })
  );
}

function deactivate() {
  if (proc) {
    sendNotification("exit", {});
    proc.kill();
    proc = null;
  }
  for (const tmp of tempJSFiles) {
    try {
      fs.unlinkSync(tmp);
    } catch {}
  }
  tempJSFiles.clear();
}

module.exports = { activate, deactivate, detectCursorZone, extractZones };
