"""Builds out/<variant>/*.html from pages/ and variants/<variant>/. Usage: python3 build.py [a b c]"""
import os, re, shutil, sys

ROOT = os.path.dirname(os.path.abspath(__file__))
PAGES = ["specimen", "login", "box", "recipe", "cook-form", "calendar"]
LABELS = {"specimen": "Parts", "login": "Log in", "box": "Box", "recipe": "Recipe", "cook-form": "Form", "calendar": "Calendar"}
variants = sys.argv[1:] or sorted(d for d in os.listdir(f"{ROOT}/variants") if os.path.isfile(f"{ROOT}/variants/{d}/style.css"))
out = f"{ROOT}/out"
os.makedirs(out, exist_ok=True)
shutil.copytree(f"{ROOT}/img", f"{out}/img", dirs_exist_ok=True)

def proto_bar(v, page):
    vs = " ".join(f'<a href="../{x}/{page}.html" data-keep {"style=font-weight:700;text-decoration:underline" if x == v else ""}>{x.upper()}</a>' for x in variants)
    ps = " ".join(f'<a href="{p}.html" data-keep {"style=font-weight:700;text-decoration:underline" if p == page else ""}>{LABELS[p]}</a>' for p in PAGES)
    return f'''<div id="proto" style="all:initial;position:fixed;z-index:9999;left:8px;right:8px;bottom:calc(8px + env(safe-area-inset-bottom));display:flex;flex-wrap:wrap;gap:6px 12px;justify-content:center;padding:8px 12px;border-radius:14px;background:rgba(20,20,20,.88);color:#fff;font:13px/1.3 -apple-system,system-ui,sans-serif">
<span style="color:#aaa">Variant</span> {vs} <span style="color:#555">|</span> {ps} <span style="color:#555">|</span> <a href="#" id="proto-theme"></a></div>
<style>#proto a{{color:#fff;text-decoration:none}} body{{padding-bottom:110px !important}}</style>
<script>(function(){{var h=document.documentElement;var q=new URLSearchParams(location.search).get("theme");try{{q=q||sessionStorage.getItem("proto-theme")}}catch(e){{}}if(q)h.dataset.theme=q;
var cur=function(){{return h.dataset.theme||(matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light")}};
var t=document.getElementById("proto-theme");var paint=function(){{t.textContent=cur()==="dark"?"☀ Light":"☾ Dark";
document.querySelectorAll("a[href$='.html']").forEach(function(a){{var u=a.getAttribute("href").split("?")[0];a.setAttribute("href",h.dataset.theme?u+"?theme="+h.dataset.theme:u)}})}};
t.onclick=function(e){{e.preventDefault();h.dataset.theme=cur()==="dark"?"light":"dark";try{{sessionStorage.setItem("proto-theme",h.dataset.theme)}}catch(e){{}}paint()}};paint()}})();</script>'''

for v in variants:
    d = f"{out}/{v}"
    os.makedirs(d, exist_ok=True)
    for f in os.listdir(f"{ROOT}/variants/{v}"):
        if f in ("pages", "_topbar.html", "PRINCIPLES.md"):
            continue
        src = f"{ROOT}/variants/{v}/{f}"
        (shutil.copytree(src, f"{d}/{f}", dirs_exist_ok=True) if os.path.isdir(src) else shutil.copy(src, d))
    vt = f"{ROOT}/variants/{v}/_topbar.html"
    topbar = open(vt).read() if os.path.isfile(vt) else open(f"{ROOT}/pages/_topbar.html").read()
    for p in PAGES:
        vp = f"{ROOT}/variants/{v}/pages/{p}.html"
        html = open(vp if os.path.isfile(vp) else f"{ROOT}/pages/{p}.html").read()
        html = html.replace("<!--STYLE-->", '<link rel="stylesheet" href="style.css" />')
        def tb(m):
            which = m.group(1)
            return topbar.replace("{{box}}", 'aria-current="page"' if which == "box" else "").replace("{{cal}}", 'aria-current="page"' if which == "cal" else "")
        html = re.sub(r"<!--TOPBAR ?(\w*)-->", tb, html)
        html = html.replace("</body>", proto_bar(v, p) + "\n</body>")
        open(f"{d}/{p}.html", "w").write(html)
    print("built", d)
