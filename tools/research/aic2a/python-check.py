import ast, json, sys, warnings
warnings.simplefilter("ignore")
def check(s):
    try:
        # AST is used to enforce the single-unit, no-import profile.
        tree = ast.parse(s, filename="source", mode="exec")
        if any(isinstance(n,(ast.Import,ast.ImportFrom)) for n in ast.walk(tree)):
            return {"status":"unsupported_request"}
        compile(s,"source","exec",dont_inherit=True,optimize=0)
    except SyntaxError as e:
        r={"status":"static_refusal","category":"syntax/structure error"}
        if e.lineno and e.offset and e.offset > 0:r.update(line=e.lineno,column=e.offset)
        return r
    except (ValueError,UnicodeError):
        return {"status":"static_refusal","category":"lexical/token error"}
    except (MemoryError,RecursionError):return {"status":"resource_limit"}
    return {"status":"static_pass"}
if __name__=="__main__":
    try: r=check(sys.stdin.buffer.read(1048577))
    except Exception:r={"status":"tool_error"}
    print(json.dumps(r,separators=(",",":")))
