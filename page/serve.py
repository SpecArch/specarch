"""Serves the page of specarch document html on this machine (ADR-276).

specarch document html <folder> --open starts it. It runs the specarch that
started it for every step: the page, the checks, the commands that only read
and the ticks on elements. It writes nothing but ticks. It uses the standard
library only.
"""

import argparse
import datetime
import hashlib
import http.server
import json
import os
import pathlib
import signal
import subprocess
import sys
import tempfile
import threading
import time
import urllib.parse
import webbrowser

LIMIT = 1 << 20  # the bytes a call may bring
FILE_POLICY = "default-src 'none';"
SERVED_POLICY = "default-src 'none'; connect-src 'self';"
NOTES = "# The marks on lines of the page that are no element of the specification.\n# An element carries its own mark, verified, in its file.\n# at | by | name | text | line\n"


class Refused(Exception):
    """A call this service does not do, with the HTTP status and the reason."""

    def __init__(self, status, reason):
        super().__init__(reason)
        self.status = status


class Tools:
    """One specarch mcp, kept running in the folder of the specification."""

    def __init__(self, program, folder):
        self.program, self.folder = program, folder
        self.lock, self.process, self.number = threading.Lock(), None, 0

    def start(self):
        self.process = subprocess.Popen([self.program, "mcp"], cwd=self.folder, stdin=subprocess.PIPE, stdout=subprocess.PIPE, encoding="utf-8")
        self.send("initialize", {"protocolVersion": "2025-11-25", "capabilities": {}, "clientInfo": {"name": "specarch-page", "version": "1"}})
        self.write({"jsonrpc": "2.0", "method": "notifications/initialized"})

    def write(self, message):
        self.process.stdin.write(json.dumps(message) + "\n")
        self.process.stdin.flush()

    def send(self, method, params):
        self.number += 1
        self.write({"jsonrpc": "2.0", "id": self.number, "method": method, "params": params})
        for line in self.process.stdout:
            answer = json.loads(line)
            if answer.get("id") == self.number:
                if "error" in answer:
                    raise Refused(502, f"specarch mcp, {method}: {answer['error'].get('message')}")
                return answer["result"]
        raise Refused(502, f"specarch mcp ended with exit status {self.process.wait()} at {method}")

    def ask(self, method, params):
        with self.lock:
            try:
                if self.process is None or self.process.poll() is not None:
                    self.start()
                return self.send(method, params)
            except (OSError, ValueError) as fault:
                if self.process is not None:
                    self.process.kill()
                self.process = None
                raise Refused(502, f"specarch mcp in {self.folder}: {fault}") from fault

    def reading(self):
        """The tools that only read, as specarch says it of each one."""
        return {one["name"]: one for one in self.ask("tools/list", {})["tools"] if one.get("annotations", {}).get("readOnlyHint") is True}

    def call(self, name, inputs):
        result = self.ask("tools/call", {"name": name, "arguments": inputs})
        return "\n".join(one.get("text", "") for one in result.get("content", [])), bool(result.get("isError"))

    def stop(self):
        if self.process is not None and self.process.poll() is None:
            self.process.stdin.close()
            try:
                self.process.wait(5)
            except subprocess.TimeoutExpired:
                self.process.kill()


def check_inputs(tool, inputs, folder):
    """The inputs of a call against the schema of its tool, and every path inside the folder of the specification."""
    schema = tool.get("inputSchema", {})
    known = schema.get("properties", {})
    if not isinstance(inputs, dict):
        raise Refused(400, f"{tool['name']}: the inputs are not an object")
    for name in schema.get("required", []):
        if name not in inputs:
            raise Refused(400, f"{tool['name']}: the input {name} is missing")
    kinds = {"string": str, "boolean": bool, "array": list, "integer": int, "number": (int, float), "object": dict}
    for name, value in inputs.items():
        if name not in known:
            raise Refused(400, f"{tool['name']}: no input is named {name}; the inputs are {', '.join(sorted(known)) or 'none'}")
        kind = known[name].get("type")
        if kind in kinds and (not isinstance(value, kinds[kind]) or isinstance(value, bool) and kind != "boolean"):
            raise Refused(400, f"{tool['name']}: the input {name} is not of the type {kind}")
        if "enum" in known[name] and value not in known[name]["enum"]:
            raise Refused(400, f"{tool['name']}: the input {name} has no value {value!r}; the values are {', '.join(map(str, known[name]['enum']))}")
        check_paths(tool["name"], name, value, folder)


def check_paths(tool, name, value, folder):
    if isinstance(value, dict):
        value = [*value.keys(), *value.values()]
    if isinstance(value, list):
        for one in value:
            check_paths(tool, name, one, folder)
    if not isinstance(value, str):
        return
    if value.startswith("-") or "\0" in value:
        raise Refused(400, f"{tool}: the input {name} may not start with - or hold a zero byte: {value!r}")
    # Each text is read as a path, for a name without a folder is one inside
    # it. The whole text and what stands after each = and each : are checked.
    for text in {value, *(value[at + 1:] for at, sign in enumerate(value) if sign in "=:")}:
        path = (folder / os.path.expanduser(text)).resolve()
        if path != folder and folder not in path.parents:
            raise Refused(403, f"{tool}: the input {name} leads outside the folder of the specification {folder}: {value}")


TICK = ("by", "name", "at", "text")


def is_ticks(value):
    """Whether a value under verified is a tick or a list of ticks."""
    return all(isinstance(one, dict) and all(isinstance(one.get(key), str) for key in TICK) for one in (value if isinstance(value, list) else [value]))


def without_ticks(value):
    """A value of the model without its ticks: a tick is no part of the text that a person reads."""
    if isinstance(value, dict):
        return {key: without_ticks(one) for key, one in value.items() if not (key in ("verified", "x-verified") and is_ticks(one))}
    if isinstance(value, list):
        return [without_ticks(one) for one in value]
    return value


class Service:
    def __init__(self, given):
        self.program, self.folder = given.specarch, pathlib.Path(given.folder).resolve()
        self.template, self.language = given.template, given.language
        self.by, self.name = given.by, given.name
        self.notes = self.folder / "verified.txt"
        self.tools = Tools(self.program, self.folder)
        self.html, self.version, self.fault, self.data = "", "", "", {"elements": {}, "lines": {}}
        self.ticks_of, self.text = {}, ""
        # A tick holds making too, so that no page is made between its
        # reading and its writing.
        self.making, self.writing, self.seen = threading.RLock(), threading.Lock(), None

    def run(self, *words):
        return subprocess.run([self.program, *words], cwd=self.folder, capture_output=True, encoding="utf-8", errors="replace", timeout=300)

    # The page.

    def stamp(self):
        """What the page is made from: the files of the specification, of its records and of the template."""
        found = []
        places = [self.folder, self.folder.parent / "records", pathlib.Path(self.template) if self.template else None]
        for place in places:
            if place is None or not place.is_dir():
                continue
            for folder, folders, files in os.walk(place):
                folders[:] = [one for one in folders if not one.startswith(".") and one != "node_modules"]
                for one in files:
                    try:
                        about = os.stat(os.path.join(folder, one))
                    except OSError:
                        continue
                    found.append((folder, one, about.st_mtime_ns, about.st_size))
        return sorted(found)

    def make(self):
        """Makes the page; when it cannot, the last good one stays and the reason is on it."""
        with self.making:
            seen = self.stamp()
            try:
                self.take(*self.made())
                self.fault = ""
            except (Refused, OSError, ValueError, KeyError, subprocess.SubprocessError) as fault:
                self.fault = str(fault) or type(fault).__name__
                print(f"specarch document html: the page is not made again, the last good one stays: {self.fault}", file=sys.stderr, flush=True)
            self.seen = seen

    def made(self):
        with tempfile.TemporaryDirectory(prefix="specarch-page-") as out:
            words = ["document", "html", str(self.folder), "--out", out]
            if self.language:
                words += ["--language", self.language]
            if self.template:
                words += ["--template", self.template]
            ran = self.run(*words)
            page = pathlib.Path(out) / "index.html"
            if not page.is_file():
                raise Refused(500, f"specarch document html ended with exit status {ran.returncode}: {(ran.stderr or ran.stdout).strip()}")
            text = page.read_text(encoding="utf-8")
            # The page names the specification from the folder it is in.
            for place in (out, pathlib.Path(out).resolve()):
                text = text.replace(os.path.relpath(self.folder, place).replace(os.sep, "/"), self.folder.name)
        if text.count(FILE_POLICY) != 1 or text.count('data-mode="file"') != 1:
            raise Refused(500, f"the template needs one time {FILE_POLICY} and one time data-mode=\"file\"; the service changes both for the page it serves")
        start = text.index(">", text.index('id="data"')) + 1
        data = json.loads(text[start:text.index("</script>", start)])
        return text.replace(FILE_POLICY, SERVED_POLICY).replace('data-mode="file"', 'data-mode="served"'), data, *self.read_ticks(data)

    def take(self, html, data, ticks, text):
        self.html, self.data, self.ticks_of, self.text = html, data, ticks, text
        self.version = hashlib.sha256(html.encode()).hexdigest()[:16]

    def follow(self):
        while True:
            time.sleep(1)
            if self.stamp() != self.seen:
                with self.making:  # a tick that is written now has ended
                    if self.stamp() != self.seen:
                        self.make()

    # The ticks.

    def read_ticks(self, data):
        """The ticks of the files as they are now, and the text of the specification without them."""
        ticks = {}
        model = self.run("model", str(self.folder))
        try:
            specification = json.loads(model.stdout)["specifications"][0]
            document = specification["document"]
            files = [document, *(one.get("document") for one in specification.get("implementations") or [])]
        except (ValueError, KeyError, IndexError, AttributeError) as fault:
            raise Refused(500, f"specarch model ended with exit status {model.returncode}: {model.stderr.strip() or fault}") from fault
        for name, (pointer, digest) in data["elements"].items():
            element = document
            for token in pointer.split("/")[1:]:
                element = element.get(token.replace("~1", "/").replace("~0", "~")) if isinstance(element, dict) else None
            if not isinstance(element, dict):
                continue
            old = {key: value for key, value in element.items() if key not in ("verified", "x-verified")}
            # Before the keyword verified, a digest was made another way.
            before = hashlib.sha256(json.dumps(old, sort_keys=True, ensure_ascii=False).encode()).hexdigest()[:12]
            for key in ("verified", "x-verified"):
                found = element.get(key)
                for one in found if isinstance(found, list) else [found]:
                    if is_ticks(one):
                        text = digest if key == "x-verified" and one["text"] == before else one["text"]
                        ticks.setdefault(name, []).append({"by": one["by"], "name": one["name"], "at": one["at"], "text": text})
        for one in self.read_notes():
            if one[0] is not None:
                at, by, name, text, line = one[0]
                ticks.setdefault(line, []).append({"by": by, "name": name, "at": at, "text": text})
        return ticks, json.dumps(without_ticks(files), sort_keys=True, ensure_ascii=False)

    def read_notes(self):
        """Each line of verified.txt: what it says, or None when it is no mark, and the line as written."""
        try:
            with open(self.notes, encoding="utf-8", newline="") as file:
                lines = file.read().splitlines(keepends=True)
        except FileNotFoundError:
            return []
        out = []
        for line in lines:
            words = line.strip().split(" | ", 4)
            out.append((words if len(words) == 5 and not line.startswith("#") else None, line))
        return out

    def state(self):
        why = "" if self.by else "no role is given; start it with --by and the key of a stakeholder"
        return {"version": self.version, "fault": self.fault, "ticks": self.ticks_of, "can": bool(self.by), "why": why, "file": self.notes.name}

    def tick(self, wanted):
        name, on, text = wanted.get("name"), wanted.get("on"), wanted.get("text")
        if set(wanted) != {"name", "on", "text"} or not isinstance(name, str) or not isinstance(on, bool) or not isinstance(text, str):
            raise Refused(400, "a mark needs name, on and text, and nothing else")
        if not self.by:
            raise Refused(403, self.state()["why"])
        with self.writing, self.making:
            if self.stamp() != self.seen:
                self.make()  # the text that the person read is compared with the text of now
            if self.fault:
                raise Refused(409, f"the page is not the specification of now: {self.fault}")
            if name in self.data["elements"]:
                pointer, now = self.data["elements"][name]
            elif name in self.data["lines"]:
                pointer, now = None, self.data["lines"][name]
            else:
                raise Refused(404, f"the page has no line {name}")
            if on and text != now:
                raise Refused(409, f"the text of {pointer or name} changed after the page was opened; read it again")
            before = self.seen
            if pointer is not None:
                words = ["verify", str(self.folder), "--by", self.by, "--name", self.name, "--element", "#" + pointer]
                ran = self.run(*words, *([] if on else ["--undo"]))
                if ran.returncode != 0:
                    raise Refused(409, f"specarch verify ended with exit status {ran.returncode}: {(ran.stderr or ran.stdout).strip()}")
            else:
                self.note(name, on, now)
            after = self.stamp()
            try:
                ticks, text_now = self.read_ticks(self.data)
            except (Refused, OSError, ValueError, subprocess.SubprocessError) as fault:
                return self.not_read(name, pointer, on, now, fault)
            # specarch verify wrote the digest of the file as it was then. A
            # change between the reading and the writing gives another digest:
            # the person did not read that text, so the tick goes away again.
            if on and pointer is not None and not any(one["by"] == self.by and one["text"] == text for one in ticks.get(name, [])):
                back = self.run(*words, "--undo")
                left = "" if back.returncode == 0 else f"; specarch verify --undo ended with exit status {back.returncode}, so take the mark out of the file by hand: {(back.stderr or back.stdout).strip()}"
                raise Refused(409, f"the text of {pointer} changed while the mark was written, so the mark is taken back; the page shows the new text in a moment; read it again{left}")
            self.ticks_of = ticks
            # Only the tick changed: the page is still the specification of
            # now. After any other change the page is made again.
            if text_now == self.text and self.only_tick(before, after, self.notes if pointer is None else None):
                self.seen = after
        return self.state()

    def not_read(self, name, pointer, on, now, fault):
        """What follows when the marks cannot be read again after one was written or taken out."""
        why = str(fault) or type(fault).__name__
        if not on:
            # The mark is out of its file, and no text waits to be compared.
            # What the page was made from stays as it was seen, so the page
            # is made again at once: that reads the marks again, or shows
            # the reason on the page.
            print(f"specarch document html: the mark of {self.by} on {pointer or name} is out of its file, and the marks are not read again: {why}", file=sys.stderr, flush=True)
            kept = {line: [one for one in marks if line != name or one["by"] != self.by] for line, marks in self.ticks_of.items()}
            self.ticks_of = {line: marks for line, marks in kept.items() if marks}
            return self.state()
        # The text of the mark was not compared with the text that the
        # person read, so the mark does not stay.
        try:
            if pointer is None:
                self.note(name, False, now)
                left = ""
            else:
                back = self.run("verify", str(self.folder), "--by", self.by, "--name", self.name, "--element", "#" + pointer, "--undo")
                left = "" if back.returncode == 0 else f"specarch verify --undo ended with exit status {back.returncode}: {(back.stderr or back.stdout).strip()}"
        except (OSError, subprocess.SubprocessError) as second:
            left = f"{type(second).__name__}: {second}"
        file = self.notes.name if pointer is None else "its file"
        end = "so the mark is taken back; mark it again" if not left else f"and the mark cannot be taken back, so it is in {file} and its text is not compared; take it out by hand: {left}"
        raise Refused(getattr(fault, "status", 500), f"the marks cannot be read again after the mark on {pointer or name} was written: {why}; {end}") from fault

    def only_tick(self, before, after, notes):
        """Whether one file changed between two stamps: verified.txt for a mark on a line, else one YAML file of the specification."""
        changed = {pathlib.Path(folder, name) for folder, name, *_ in set(before or []) ^ set(after)}
        if len(changed) != 1:
            return False
        file = changed.pop()
        if notes is not None:
            return file == notes
        return self.folder in file.parents and file.suffix in (".yaml", ".yml")

    def note(self, name, on, text):
        """One mark of a role on a line; every other line stays as it is."""
        lines = [line for words, line in self.read_notes() if words is None or words[4] != name or words[1] != self.by]
        if not lines:
            lines = [NOTES]
        if on:
            if not lines[-1].endswith("\n"):
                lines[-1] += "\n"
            at = datetime.datetime.now().astimezone().isoformat(timespec="seconds")
            lines.append(" | ".join([at, self.by, " ".join(self.name.replace("|", " ").split()), text, name]) + "\n")
        beside = self.notes.with_name(f".{self.notes.name}.{os.getpid()}")
        with open(beside, "w", encoding="utf-8", newline="") as file:
            file.write("".join(lines))
        os.replace(beside, self.notes)

    # The commands.

    def validate(self, wanted):
        if wanted:
            raise Refused(400, "validate takes no input: it checks the folder of the page")
        text, _ = self.tools.call("validate", {"paths": ["."]})
        try:
            # What standard error said stands after the JSON.
            return {"diagnostics": json.JSONDecoder().raw_decode(text)[0].get("diagnostics") or []}
        except ValueError:
            raise Refused(502, f"specarch validate: {text}") from None

    def command(self, wanted):
        if set(wanted) != {"tool", "inputs"}:
            raise Refused(400, "a command needs tool and inputs, and nothing else")
        tools = self.tools.reading()
        tool = tools.get(wanted["tool"]) if isinstance(wanted["tool"], str) else None
        if tool is None:
            raise Refused(403, f"{wanted['tool']} is no command that only reads; the commands are {', '.join(sorted(tools))}")
        check_inputs(tool, wanted["inputs"], self.folder)
        text, failed = self.tools.call(tool["name"], wanted["inputs"])
        return {"text": text, "isError": failed}


class Handler(http.server.BaseHTTPRequestHandler):
    server_version, sys_version = "specarch", ""

    def answer(self, status, kind, text):
        body = text.encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", f"{kind}; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("X-Frame-Options", "DENY")
        self.send_header("Referrer-Policy", "no-referrer")
        self.send_header("Cross-Origin-Resource-Policy", "same-origin")
        self.end_headers()
        self.wfile.write(body)

    def check(self, writes):
        """Another website can send a call here, but not with this Host and this Origin."""
        hosts = [f"127.0.0.1:{self.server.server_port}", f"localhost:{self.server.server_port}"]
        host, origin = self.headers.get("Host"), self.headers.get("Origin")
        if host not in hosts:
            raise Refused(403, f"the Host {host!r} is not this page; it is {hosts[0]}")
        if origin is None and writes or origin is not None and origin != f"http://{host}":
            raise Refused(403, f"the Origin {origin!r} is not this page; it is http://{host}")

    def handled(self, writes, work):
        try:
            self.check(writes)
            status, kind, text = 200, *work()
        except Refused as fault:
            status, kind, text = fault.status, "application/json", json.dumps({"error": str(fault)})
        except (OSError, ValueError, subprocess.SubprocessError) as fault:
            status, kind, text = 500, "application/json", json.dumps({"error": f"{type(fault).__name__}: {fault}"})
        try:
            self.answer(status, kind, text)
        except (BrokenPipeError, ConnectionResetError):
            pass  # the page was closed

    def do_GET(self):
        service, path = self.server.service, urllib.parse.urlsplit(self.path).path

        def work():
            if path == "/":
                return "text/html", service.html
            if path == "/state":
                return "application/json", json.dumps(service.state())
            if path == "/tools":
                return "application/json", json.dumps({"tools": list(service.tools.reading().values())})
            raise Refused(404, f"no such page: {path}")

        self.handled(False, work)

    def do_POST(self):
        service, path = self.server.service, urllib.parse.urlsplit(self.path).path

        def work():
            does = {"/tick": service.tick, "/validate": service.validate, "/run": service.command}.get(path)
            if does is None:
                raise Refused(404, f"no such call: {path}")
            if (self.headers.get("Content-Type") or "").partition(";")[0].strip() != "application/json":
                raise Refused(415, "a call brings application/json")
            size = self.headers.get("Content-Length") or ""
            if not size.isdigit() or int(size) > LIMIT:
                self.close_connection = True
                if size.isdigit():
                    self.rfile.read(min(int(size), 2 * LIMIT))  # else the page gets a broken connection and no reason
                raise Refused(413, f"a call says its length, up to {LIMIT} bytes; this one says {size!r}")
            try:
                wanted = json.loads(self.rfile.read(int(size)).decode("utf-8"))
            except ValueError as fault:
                raise Refused(400, f"a call brings a JSON object, and this is no JSON: {fault}") from None
            if not isinstance(wanted, dict):
                raise Refused(400, "a call brings a JSON object")
            return "application/json", json.dumps(does(wanted))

        self.handled(True, work)

    def log_message(self, form, *values):
        # The page asks for its state every two seconds; only a refusal is told.
        if len(values) > 1 and str(values[1]).startswith(("4", "5")):
            print(f"specarch document html: {form % values}", file=sys.stderr, flush=True)


def main():
    if sys.version_info < (3, 9):
        sys.exit(f"serve.py needs Python 3.9 or later; this is Python {sys.version.split()[0]} at {sys.executable}")
    words = argparse.ArgumentParser(description=__doc__)
    words.add_argument("--specarch", required=True)
    words.add_argument("--folder", required=True)
    words.add_argument("--template", default="")
    words.add_argument("--language", default="")
    words.add_argument("--port", type=int, default=0)
    words.add_argument("--by", default="")
    words.add_argument("--name", default="")
    given = words.parse_args()
    service = Service(given)
    service.make()
    if not service.html:
        sys.exit(f"specarch document html: the page cannot be made: {service.fault}")
    try:
        server = http.server.ThreadingHTTPServer(("127.0.0.1", given.port), Handler)
    except OSError as fault:
        sys.exit(f"specarch document html: cannot serve on 127.0.0.1:{given.port}: {fault}; give another --port, or none for a free one")
    server.daemon_threads, server.service = True, service
    address = f"http://127.0.0.1:{server.server_port}/"
    print(address, flush=True)
    print("specarch document html: the page is served on this machine only; stop it with Control-C", file=sys.stderr, flush=True)
    threading.Thread(target=service.follow, daemon=True).start()
    for one in (signal.SIGINT, signal.SIGTERM):
        signal.signal(one, lambda *_: threading.Thread(target=server.shutdown, daemon=True).start())
    webbrowser.open(address)
    try:
        server.serve_forever()
    finally:
        service.tools.stop()


if __name__ == "__main__":
    main()
