# Show both Readings instead of choosing one

When color bands are valid read from either end, `decode` shows both Readings, the one as typed first, unless the two
are identical, as when the bands are the same in either order (`brown black brown`); then the Reading appears once. We
do not pick between differing Readings, even when only one is a Standard value: nothing in the Marking says which end
comes first, and a confident wrong value is worse than two candidates.

The cost is that common Markings such as `yellow violet red` print two lines, and `--json` callers must check for
`reversed_reading`, which is omitted when there is only one Reading.
