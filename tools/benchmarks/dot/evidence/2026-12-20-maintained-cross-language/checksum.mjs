function checksum(n) {
    let s = 37;
    for (let i = 0; i < n; i++) s = (s * 17 + i) % 1000003;
    return s;
}
const n = Number(process.argv[2]), rounds = Number(process.argv[3]);
if (!rounds) {
    console.log(checksum(n));
} else {
    const ns = [];
    let first;
    for (let i = -30; i < rounds; i++) {
        const start = process.hrtime.bigint();
        const got = checksum(n);
        const elapsed = Number(process.hrtime.bigint() - start);
        if (first !== undefined && first !== got) throw new Error("inconsistent result");
        first = got;
        if (i >= 0) ns.push(elapsed);
    }
    console.log(JSON.stringify({ns, output: first + "\n"}));
}
