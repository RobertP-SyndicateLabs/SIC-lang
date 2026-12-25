# Qualification scope

For each retained/warmup timing sample both n and n+1 are exercised in
alternating order following two untimed successful checks. Every timed
call independently compares against its closed-form result.
The SIC calls also check exact logical step count, no refusal, explicit
return and invocation depth restoration through r2cAssert. Prepared
manuscripts are privately admitted by the pinned existing R.3b.1a setup.

With 0<=n<=10001, all loop indices are <=10001; local initializer i+2+1
<=10003, inner j<=3, each nested intermediate has magnitude less than
3*(10001+3), and even a crude triangle bound of 3*n*(2*n+3)+2 is
< 2^31. Every small arithmetic intermediate is thus exactly representable
in signed 64-bit and JavaScript Number. This is a finite-domain
qualification, not a full numeric equivalence claim. Wide loops use
seed 2^1024 and monotone increasing nonnegative additions; all
intermediates <=2^1024+10001*10002/2, below the magnitude ceiling.
The separately measured positive-wide lane additionally checks both
wide intermediate additions (SIC checks numerical bounds normally).
It tests successful executions only; refusal/demotion/promotion
boundary qualification is explicitly deferred.

Not tested here: general external ceiling refusal equivalence, full
governance, cancellation prefix or last-commit state on external
implementations, CLI startup, actual peak memory, Android, concurrency,
policy and JSON, alternative external compilers/runtimes. Existing
R.3b.1a qualification remains pinned; no new evaluator modifications
or claims of production equivalence. Source-level fidelity for ordinary
external functions is the manually inspected mathematical correspondence
and checked result oracle, not independent proof of SIC-to-target lowering.
