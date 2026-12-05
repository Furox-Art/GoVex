const vscode = require("vscode");
const { spawn } = require("child_process");
const fs = require("fs");

let proc = null;
let diagCollection = null;
let nextId = 1;
const pending = new Map();
let readBuf = Buffer.alloc(0);

// Virtual document store for VS Code's native HTML, CSS, and JS language servers
const virtualContents = new Map();
const virtualChanged = new vscode.EventEmitter();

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

function inRanges(offset, ranges) {
  return ranges.some(([s, e]) => offset >= s && offset <= e);
}

function detectCursorZone(text, offset) {
  const { cssRanges, jsRanges, goBlockRanges, htmlRanges } = extractZones(text);
  if (inRanges(offset, cssRanges)) return { zone: "css", ranges: cssRanges };
  if (inRanges(offset, jsRanges)) return { zone: "js", ranges: jsRanges };
  if (inRanges(offset, htmlRanges)) {
    // Check if cursor is inside `{...}` Go interpolation within HTML
    const before = text.slice(0, offset);
    const lastOpen = before.lastIndexOf("{");
    const lastClose = before.lastIndexOf("}");
    if (lastOpen > lastClose) {
      return { zone: "go", ranges: [] };
    }
    if (inRanges(offset, goBlockRanges)) {
      // Check if cursor is inside `<tag>` inside `@go(...)`, otherwise Go
      const lastLt = before.lastIndexOf("<");
      const lastGt = before.lastIndexOf(">");
      if (lastLt > lastGt) {
        return { zone: "html", ranges: htmlRanges };
      }
      return { zone: "go", ranges: [] };
    }
    return { zone: "html", ranges: htmlRanges };
  }
  return { zone: "go", ranges: [] };
}

async function forwardVirtualCompletion(doc, pos, ext, maskedText) {
  const vUri = vscode.Uri.parse(
    `gox-embedded://embedded${encodeURIComponent(doc.uri.path)}.${ext}`
  );
  virtualContents.set(vUri.toString(), maskedText);
  virtualChanged.fire(vUri);
  try {
    await vscode.workspace.openTextDocument(vUri);
    const res = await vscode.commands.executeCommand(
      "vscode.executeCompletionItemProvider",
      vUri,
      pos
    );
    if (!res) return [];
    return Array.isArray(res) ? res : res.items || [];
  } catch {
    return [];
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

  // Register virtual document provider for native HTML, CSS, and JS completion forwarding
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
        async provideCompletionItems(doc, pos) {
          const text = doc.getText();
          const offset = doc.offsetAt(pos);
          const { zone, ranges } = detectCursorZone(text, offset);

          const results = [];

          if (zone === "css") {
            const masked = maskKeepRanges(text, ranges);
            results.push(...(await forwardVirtualCompletion(doc, pos, "css", masked)));
          } else if (zone === "js") {
            const masked = maskKeepRanges(text, ranges);
            results.push(...(await forwardVirtualCompletion(doc, pos, "js", masked)));
          } else if (zone === "html") {
            const masked = maskKeepRanges(text, ranges);
            results.push(...(await forwardVirtualCompletion(doc, pos, "html", masked)));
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
}

module.exports = { activate, deactivate };
