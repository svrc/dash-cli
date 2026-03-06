# DASH CLI (Docker Agents and Systems Haven)

The DASH CLI is the official command line client for the DASH platform. It's a fork of the Cloud Foundry CLI rebranded for an agentic cloud platform. DASH is built on Cloud Foundry's abstractions and is compatible with Korifi (Cloud Foundry on Kubernetes).

View the latest help by running `dash help -a` to view the help for all commands available in your currently installed version.

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

***
<p align="left">
<b>Sections: </b>
<b><a href="#getting-started">Getting Started</a></b>
|
<b><a href="#known-issues">Known Issues</a></b>
|
<b><a href="#plugin-development">Plugin Development</a></b>
|
<b><a href="#contributing">Contributing</a></b>
</p>

***

## Getting Started

Once installed, you can log in and push an agent.

The DASH CLI is backed by the v3 CC API (with the exception of plugins).

If you have any questions, please open a GitHub issue.

## Known Issues

**Note:** For most up-to-date information in issues and workarounds please review the open and closed github issues.

* On Windows in Cygwin and Git Bash, interactive password prompts (in `dash login`) do not hide the password properly from stdout. Please use an alternative command (non-interactive authentication `dash auth` instead of `dash login`) to work around this. Or, use the Windows `cmd` command line.
* On Windows, `dash ssh` may not display correctly if the `TERM` is not set. We've found that setting `TERM` to `msys` fixes some of these issues.
* On Windows, `dash ssh` will hang when run from the MINGW32 or MINGW64 shell. A workaround is to use PowerShell instead.
* DASH CLI/GoLang do not use OpenSSL. Custom/Self Signed Certificates need to be installed in specific locations in order to `login`/`auth` without `--skip-ssl-validation`.
* API tracing to terminal (using `DASH_TRACE=true`, `-v` option or `dash config --trace`) doesn't work well with some CLI plugin commands. Trace to file works fine. On Linux, `DASH_TRACE=/dev/stdout` works too.
* .dashignore used in `dash push` must be in UTF-8 encoding for CLI to interpret correctly.
* On Linux, when encountering message "bash: .dash: No such file or directory", ensure that you're using the correct binary or installer for your architecture.
* X-Cf-Warnings are printed through the `stdout`, if that's an inconvenience you could set `DASH_RAISE_ERROR_ON_WARNINGS` and in that case warnings will be printed through the `stderr`.

## Plugin Development

The DASH CLI supports external code execution via the plugins API. For more information follow [the DASH CLI plugin development guide](plugin/plugin_examples).

When importing the plugin code use `import "code.dash.sh/cli/v9/plugin"`.

## Contributing

Please read the [contributors' guide](.github/CONTRIBUTING.md)

If you'd like to submit updated translations, please see the [i18n README](cf/i18n/README-i18n.md) for instructions on how to submit an update.
