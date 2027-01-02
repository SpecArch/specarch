"""Makes the page of specarch document html (ADR-276).

It reads the content of the page as JSON from standard input and writes the
HTML to standard output. The program specarch makes the content; this file,
template.html, page.css and page.js say how it looks. It uses the standard
library only, and it runs as

    python3 -I render.py < content.json > index.html

A block that cannot be drawn stands on the page with its error, and the
error is on standard error too. The rest of the page is there.
"""

import base64
import hashlib
import html
import json
import pathlib
import re
import sys
import traceback

HERE = pathlib.Path(__file__).resolve().parent

if sys.version_info < (3, 9):
    sys.exit(f"render.py needs Python 3.9 or later; this is Python {sys.version.split()[0]} at {sys.executable}")


def esc(text):
    return html.escape(str(text), quote=True)


def spans(runs):
    """A text with its styles and links."""
    out = []
    for run in runs or []:
        text = esc(run["text"]).replace("\n", "<br>")
        if run.get("code"):
            text = f"<code>{text}</code>"
        if run.get("italic"):
            text = f"<em>{text}</em>"
        if run.get("strong"):
            text = f"<strong>{text}</strong>"
        if run.get("to"):
            text = f'<a href="#{esc(run["to"])}">{text}</a>'
        elif run.get("uri"):
            text = f'<a href="{esc(run["uri"])}" rel="noreferrer">{text}</a>'
        out.append(text)
    return "".join(out)


def places(pointers):
    """The places of the elements that stand at a line."""
    return "".join(f'<span class="at" id="{esc(one)}"></span>' for one in pointers or [])


def identity(one):
    return f' id="{esc(one["id"])}"' if one.get("id") else ""


def cell(tag, runs, before=""):
    """A cell; a value of several lines keeps them."""
    if len(runs) == 1 and runs[0].get("code") and "\n" in runs[0]["text"]:
        return f"<{tag}>{before}<pre><code>{esc(runs[0]['text'])}</code></pre></{tag}>"
    return f"<{tag}>{before}{spans(runs)}</{tag}>"


def heading(block, words):
    level = min(block.get("level", 1) + 1, 6)  # the title of the page is its h1
    line = f' data-line="{esc(block["line"])}"' if block.get("line") else ""
    return f'<h{level}{identity(block)}{line}>{places(block.get("pointers"))}{spans(block["text"])}</h{level}>'


def paragraph(block, words):
    if block.get("back"):
        back = f' <a class="back" href="#{esc(block["back"])}" title="{esc(words["mark"])}">↑</a>'
        return f'<p class="mark"{identity(block)}>{places(block.get("pointers"))}{spans(block["text"])}{back}</p>'
    return f'<p{identity(block)}>{places(block.get("pointers"))}{spans(block["text"])}</p>'


def quote(block, words):
    return f'<blockquote>{places(block.get("pointers"))}{spans(block["text"])}</blockquote>'


def table(block, words):
    rows = block.get("rows") or []
    if not rows:
        return ""
    head = "".join(cell("th", one) for one in rows[0]["cells"])
    body = []
    for row in rows[1:]:
        cells = [cell("td", one, places(row.get("pointers")) if i == 0 else "") for i, one in enumerate(row["cells"])]
        body.append(f"<tr{identity(row)}>{''.join(cells)}</tr>")
    even = ' class="even"' if block.get("even") else ""  # a table of steps
    return f'<div class="scroll"><table{even}><thead><tr>{head}</tr></thead><tbody>\n' + "\n".join(body) + "\n</tbody></table></div>"


def items(block, words):
    tag = "ol" if block.get("ordered") else "ul"
    out = []
    for one in block.get("items") or []:
        number = re.fullmatch(r"(\d+)[.)]", one["label"]) if tag == "ol" else None
        value = f' value="{number[1]}"' if number else ""
        out.append(f'<li{identity(one)}{value}>{places(one.get("pointers"))}{spans(one["text"])}{blocks(one.get("sub"), words)}</li>')
    return f"<{tag}>" + "\n".join(out) + f"</{tag}>"


def code(block, words):
    note = f'<p class="note">{esc(block["alt"])}</p>' if block.get("alt") else ""
    return f'{note}<pre>{places(block.get("pointers"))}<code>{esc(block.get("code", ""))}</code></pre>'


def drawing_id(block):
    """A drawing has no name of its own, so its address is its text."""
    return "drawing-" + digest(block["code"])


def diagram(block, words):
    width, height = block["width"], block["height"]
    return (f'<figure class="drawing" data-line="{drawing_id(block)}">{places(block.get("pointers"))}<div class="scroll">'
            f'<svg class="drawing" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width:g} {height:g}" width="{width:g}" height="{height:g}" role="img" aria-label="{esc(block["alt"])}">'
            f'{block["code"]}</svg></div></figure>')


def image(block, words):
    data = base64.b64encode(block["code"].encode()).decode()
    return f'<figure class="image" data-line="{drawing_id(block)}"><img src="data:image/svg+xml;base64,{data}" alt="{esc(block["alt"])}"></figure>'


def screen(block, words):
    return f'<figure class="screen"><iframe sandbox="" loading="lazy" title="{esc(block["alt"])}" srcdoc="{esc(block["code"])}"></iframe></figure>'


KINDS = {"heading": heading, "paragraph": paragraph, "quote": quote, "table": table, "list": items, "code": code, "diagram": diagram, "image": image, "screen": screen, "rule": lambda block, words: "<hr>"}


def blocks(given, words):
    out = []
    for block in given or []:
        try:
            out.append(KINDS[block["kind"]](block, words))
        except Exception as fault:  # one block never takes the page away
            what = f"{type(fault).__name__}: {fault}"
            at = traceback.extract_tb(fault.__traceback__)[-1]
            name = block.get("id") or block.get("kind")
            print(f"specarch document html: the block {name} is not drawn: {what} ({pathlib.Path(at.filename).name}:{at.lineno})", file=sys.stderr)
            out.append(f'<p class="fault">{esc(name)}: {esc(what)}</p>')
    return "\n".join(out)


def digest(value):
    text = value if isinstance(value, str) else json.dumps(value, sort_keys=True, ensure_ascii=False)
    return hashlib.sha256(text.encode()).hexdigest()[:12]


def plain(runs):
    return "".join(one["text"] for one in runs or [])


def without_places(value):
    """Blocks without their ids and links, and without the file and line of a value: they say where a text stands and not what it says."""
    if isinstance(value, list):
        return [without_places(one) for one in value if not (isinstance(one, dict) and one.get("place"))]
    if isinstance(value, dict):
        return {key: without_places(one) for key, one in value.items() if key not in ("id", "to", "pointers", "back", "line")}
    return value


def lines_of(content):
    """What a person can tick beside the elements: a heading at which no element stands, with the text up to the next heading, and each picture.

    A document that stands in two books has one name for its line there."""
    elements = {one["id"] for one in content["elements"]}
    out = {}
    for tab in content["tabs"]:
        for part in tab["parts"]:
            given = part["blocks"] or []
            for i, block in enumerate(given):
                if block["kind"] in ("diagram", "image"):
                    out[drawing_id(block)] = digest(block["code"])
                if block["kind"] != "heading" or not block.get("id") or elements & set(block.get("pointers") or []):
                    continue
                end = i + 1
                while end < len(given) and given[end]["kind"] != "heading":
                    end += 1
                if tab["kind"] != "others" or end > i + 1:
                    block["line"] = block["id"].partition("/")[2] if tab["kind"] == "book" and part["name"] not in ("front", "problems") else block["id"]
                    out[block["line"]] = digest([[one["kind"], one.get("text"), one.get("rows"), one.get("items"), one.get("code")] for one in without_places(given[i:end])])
    return out


# The contents list of a tab has up to five levels: the headings, and above three
# or more that share their first words, a group with those words.
DEPTH = 5


def shared(text):
    """The words in front that headings share, and what is left: "Decisions ADR-1: x", "States of the order"."""
    found = re.fullmatch(r"(\S.*?) ((?:[A-Z]+-)\d+: .*|[A-Z]{2,}: .*)", text)
    if found:
        return found[1], found[2]
    found = re.fullmatch(r"(.+?) of (?:the )?(.+)", text)
    return (f"{found[1]} of", found[2][:1].upper() + found[2][1:]) if found else None


def tree(tab):
    """The headings of a tab, each one under the heading of a higher rank before it."""
    top = []
    above = [(0, top)]
    for part in tab["parts"]:
        for block in part["blocks"] or []:
            if block["kind"] != "heading" or not block.get("id"):
                continue
            level = block.get("level", 1)
            while above[-1][0] >= level:
                above.pop()
            node = {"id": block["id"], "text": plain(block["text"]), "kids": []}
            above[-1][1].append(node)
            above.append((level, node["kids"]))
    return top


def grouped(nodes, level, parent=""):
    """Three or more neighbours with the same first words stand as one group."""
    out, i = [], 0
    while i < len(nodes):
        head, end = shared(nodes[i]["text"]), i + 1
        while head and end < len(nodes) and (shared(nodes[end]["text"]) or ("",))[0] == head[0]:
            end += 1
        if end - i < 3 or level >= DEPTH:  # a group at the last level would hide its headings
            out += nodes[i:end]
        else:
            short = [dict(one, text=shared(one["text"])[1]) for one in nodes[i:end]]
            word = head[0].removesuffix(" of")
            if re.search(rf"\b{re.escape(word)}\b", parent, re.IGNORECASE):  # the heading above names the group already
                out += short
            else:
                out.append({"id": nodes[i]["id"], "text": f"{head[0]} …" if head[0].endswith(" of") else word, "kids": short, "group": True})
        i = end
    return out


def entries(nodes, level, parent=""):
    out = []
    for one in grouped(nodes, level, parent):
        inside = ""
        if level < DEPTH and one["kids"]:
            inside = f'<ul class="open">{entries(one["kids"], level + 1, one["text"])}</ul>'
        kind = f"l{level} group" if one.get("group") else f"l{level}"
        out.append(f'<li class="{kind}"><a href="#{esc(one["id"])}">{esc(one["text"])}</a>{inside}</li>')
    return "\n".join(out)


def side(tab):
    """The list of the headings of a tab."""
    return f'<ul data-book="{esc(tab["id"])}">' + entries(tree(tab), 1) + "</ul>"


def book(tab, words):
    parts = "\n".join(f'<article>{blocks(part["blocks"], words)}</article>' for part in tab["parts"])
    return f'<section class="book {esc(tab["kind"])}" id="{esc(tab["id"])}" aria-label="{esc(tab["name"])}">\n<p class="bookname">{esc(tab["name"])}</p>\n{parts}\n</section>'


def tab_link(tab, words):
    left = f' <small title="{esc(words["left"].replace("%d", str(tab["left"])))}">{tab["left"]}</small>' if tab.get("left") else ""
    return f'<a href="#{esc(tab["id"])}" data-book="{esc(tab["id"])}">{esc(tab["name"])}{left}</a>'


def data(value):
    """JSON inside a script element: no text in it can end the element."""
    return json.dumps(value, sort_keys=True, ensure_ascii=False).replace("&", "\\u0026").replace("<", "\\u003c").replace(">", "\\u003e")


def page(content):
    words = content["words"]
    lines = lines_of(content) if content["elements"] else {}  # it names the lines, so it comes before the books
    values = {
        "HEADER": content["header"],
        "LANGUAGE": esc(content["language"] or "en"),
        "TITLE": esc(content["title"]),
        "VERSION": esc(words["version"].replace("%s", content["version"])),
        "STYLE": content["diagramCSS"] + (HERE / "page.css").read_text(encoding="utf-8"),
        "SCRIPT": (HERE / "page.js").read_text(encoding="utf-8"),
        "TABS": "\n".join(tab_link(tab, words) for tab in content["tabs"]),
        "SIDE": "\n".join(side(tab) for tab in content["tabs"]),
        "BOOKS": "\n".join(book(tab, words) for tab in content["tabs"]),
        "DATA": data({"words": words, "elements": {one["id"]: [one["pointer"], one["digest"]] for one in content["elements"]}, "lines": lines}),
    }
    values.update({f"WORD {name}": esc(text) for name, text in words.items()})
    template = (HERE / "template.html").read_text(encoding="utf-8")
    unknown = sorted(set(re.findall(r"\{\{([A-Za-z ]+)\}\}", template)) - set(values))
    if unknown:
        sys.exit(f"{HERE / 'template.html'}: no such value: {', '.join(unknown)}; the values are {', '.join(sorted(values))}")
    return re.sub(r"\{\{([A-Za-z ]+)\}\}", lambda found: values[found[1]], template)


def main():
    content = json.loads(sys.stdin.buffer.read().decode("utf-8"))
    sys.stdout.buffer.write(page(content).encode("utf-8"))


if __name__ == "__main__":
    main()
