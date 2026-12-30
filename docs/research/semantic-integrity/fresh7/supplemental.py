"""Overlay only tests; no candidate source or Git tree changes."""
import pathlib,json,tempfile,subprocess,sys
root=pathlib.Path(sys.argv[1]).resolve()
extra=pathlib.Path(__file__).with_name("supplemental_test.go.in").read_text()
orig=root/"compiler/renewal_preview_test.go"
with tempfile.TemporaryDirectory() as td:
    p=pathlib.Path(td)/"renewal_test.go";p.write_text(orig.read_text()+extra)
    ov=pathlib.Path(td)/"overlay.json";ov.write_text(json.dumps({"Replace":{str(orig):str(p)}}))
    subprocess.run(["go","test","-count=1","-v","-overlay",str(ov),"-run","^TestFRESH7Supplemental","./compiler"],cwd=root,check=True)
