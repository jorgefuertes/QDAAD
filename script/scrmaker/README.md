# Two stub units, so that SCRMAKER will build

`work/additional_sources/SCRMAKER.PAS` is the reference image converter, and it
is the source that settles the `.MSD` format of the PC target and the `.128` of
the +3 and the 128K. It does not build on its own: its `USES` line names
`SimpleRLEBlockCompressor` and `ZX0Compressor`, and neither unit was published
with it.

These two are stubs that satisfy the linker and nothing else. Both halt with a
message if anything calls them, which is deliberate: a stub that returned empty
bytes would make SCRMAKER write a file that looks like a conversion and is not.

Nothing on the `pc` target reaches them — `CompressBuffer` is what the `c64`
and `cpc` targets call and `ZX0Compress` the SAM Coupé's — so
[compare-scrmaker.sh](../compare-scrmaker.sh) builds SCRMAKER with these and
uses it for `pc` only.

And `CompressBuffer` would not help on the Commodore even if the real unit
turned up. SCRMAKER's own comment describes that format as having two mark
bytes and a block-repeat coding; the interpreter DAAD READY ships reads one
mark and no block repeat, and a second marker at offset 1 would be eaten as a
literal and shift the whole stream. DAAD READY agrees — its C64 target calls
`SC2DAAD` and never SCRMAKER. See internal/pack/c64images.go, which has the
addresses it was read out of.

If the real units ever turn up, delete these and the harness keeps working: it
compiles whatever is beside the source.
