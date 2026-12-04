const vscode = require("vscode");
const { spawn } = require("child_process");
const fs = require("fs");

let proc = null;
let diagCollection = null;
let nextId = 1;
const pending = new Map();
let readBuf = Buffer.alloc(0);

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

function activate(context) {
  diagCollection = vscode.languages.createDiagnosticCollection("gox");
  context.subscriptions.push(diagCollection);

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
          const res = await sendRequest("textDocument/completion", {
            textDocument: { uri: doc.uri.toString() },
            position: { line: pos.line, character: pos.character },
          });
          if (!res || !Array.isArray(res.items)) return [];
          return res.items.map((it) => {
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
            return ci;
          });
        },
      },
      "@",
      '"',
      "{",
      "."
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
