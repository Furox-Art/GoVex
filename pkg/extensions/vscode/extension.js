const vscode = require("vscode");
const { spawn } = require("child_process");
const fs = require("fs");
const path = require("path");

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
    }, 2000);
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

  // 3. return (...) HTML views
  const retRe = /\breturn\s*\(/g;
  while ((m = retRe.exec(text)) !== null) {
    const openIdx = m.index + m[0].length - 1;
    const closeIdx = findMatchingParen(text, openIdx);
    htmlRanges.push([openIdx + 1, closeIdx]);
  }

  return { cssRanges, jsRanges, htmlRanges };
}

function inRanges(offset, ranges) {
  return ranges.some(([s, e]) => offset >= s && offset <= e);
}

function detectCursorZone(text, offset) {
  const { cssRanges, jsRanges, htmlRanges } = extractZones(text);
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
    return { zone: "html", ranges: htmlRanges };
  }
  return { zone: "go", ranges: [] };
}

async function forwardVirtualCompletion(doc, pos, ext, maskedText) {
  const vUri = vscode.Uri.parse(`gox-embedded://embedded${encodeURIComponent(doc.uri.path)}.${ext}`);
  virtualContents.set(vUri.toString(), maskedText);
  virtualChanged.fire(vUri);
  try {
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

// Forward Go completions to the official Go extension (`gopls`) via the Vex-generated `.gox/gen/` file
async function forwardGoCompletion(doc, pos) {
  const filePath = doc.uri.fsPath;
  if (!filePath || !filePath.endsWith(".gox")) return [];

  const text = doc.getText();
  const modMatch = text.match(/^\s*mod\s+([a-zA-Z_][a-zA-Z0-9_]*)/m);
  if (!modMatch) return [];
  const modName = modMatch[1];
  const genBase = path.basename(filePath, ".gox").toLowerCase() + "_gox.go";

  // Search up for `.gox/gen/<mod>/<base>_gox.go` or `gen/<mod>/<base>_gox.go`
  let dir = path.dirname(filePath);
  let genPath = null;
  for (let i = 0; i < 5; i++) {
    const c1 = path.join(dir, ".gox", "gen", modName, genBase);
    const c2 = path.join(dir, "gen", modName, genBase);
    if (fs.existsSync(c1)) {
      genPath = c1;
      break;
    }
    if (fs.existsSync(c2)) {
      genPath = c2;
      break;
    }
    const parent = path.dirname(dir);
    if (parent === dir) break;
    dir = parent;
  }
  if (!genPath) return [];

  try {
    const genText = fs.readFileSync(genPath, "utf8");
    const genLines = genText.split("\n");
    const curLineTrim = doc.lineAt(pos.line).text.slice(0, pos.character).trim();
    if (!curLineTrim) return [];

    // Locate matching line in generated Go file to query `gopls`
    const prefix = curLineTrim.slice(0, Math.min(curLineTrim.length, 24));
    let targetLine = -1;
    for (let i = 0; i < genLines.length; i++) {
      if (genLines[i].includes(prefix)) {
        targetLine = i;
        break;
      }
    }
    if (targetLine === -1) return [];

    const genLineStr = genLines[targetLine];
    const col = genLineStr.indexOf(prefix) + curLineTrim.length;
    const genUri = vscode.Uri.file(genPath);
    const res = await vscode.commands.executeCommand(
      "vscode.executeCompletionItemProvider",
      genUri,
      new vscode.Position(targetLine, Math.min(col, genLineStr.length))
    );
    if (!res) return [];
    return Array.isArray(res) ? res : res.items || [];
  } catch {
    return [];
  }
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

          // 1. Forward to VS Code's built-in HTML / CSS / JS / Go (`gopls`) extensions
          if (zone === "css") {
            const masked = maskKeepRanges(text, ranges);
            results.push(...(await forwardVirtualCompletion(doc, pos, "css", masked)));
          } else if (zone === "js") {
            const masked = maskKeepRanges(text, ranges);
            results.push(...(await forwardVirtualCompletion(doc, pos, "js", masked)));
          } else if (zone === "html") {
            const masked = maskKeepRanges(text, ranges);
            results.push(...(await forwardVirtualCompletion(doc, pos, "html", masked)));
          } else if (zone === "go") {
            results.push(...(await forwardGoCompletion(doc, pos)));
          }

          // 2. Merge GoX-specific completions from `gox lsp` (@go, @js, @style, from...use)
          const res = await sendRequest("textDocument/completion", {
            textDocument: { uri: doc.uri.toString() },
            position: { line: pos.line, character: pos.character },
          });
          if (res && Array.isArray(res.items)) {
            for (const it of res.items) {
              const ci = new vscode.CompletionItem(it.label);
              ci.detail = it.detail;
              if (it.insertText) {
                ci.insertText =
                  it.insertTextFormat === 2
                    ? new vscode.SnippetString(it.insertText)
                    : it.insertText;
              }
              if (it.kind === 9) ci.kind = vscode.CompletionItemKind.Module;
              else if (it.kind === 7) ci.kind = vscode.CompletionItemKind.Class;
              else if (it.kind === 15) ci.kind = vscode.CompletionItemKind.Snippet;
              results.push(ci);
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
    )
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
