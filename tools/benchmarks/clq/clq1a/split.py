import pathlib,sys
for p in pathlib.Path(sys.argv[1]).glob('session-*.csv'):
    data=p.read_text().splitlines()
    for i in range(1,len(data),180):
        p.with_name(f"{p.stem}-part-{(i-1)//180+1:02}.csv").write_text("\n".join([data[0]]+data[i:i+180])+"\n")
    p.unlink()
