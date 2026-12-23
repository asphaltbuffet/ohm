# Use sealeye as the CLI framework

ohm uses [sealeye](https://github.com/asphaltbuffet/sealeye) instead of Cobra. Commands get typed input and return a
result, which gives ohm `--json` and tests that run a whole command line in memory. We take sealeye's behaviour as it
is rather than imitating Cobra's: results go to stdout, usage errors exit 2, and there is one manual page.

The cost is that sealeye is pre-1.0, so its API can change, and it needs Go 1.27 or later. ohm is also a real program
to try sealeye on: problems found here are filed as sealeye issues.
