### Downloading the latest V7 DASH CLI

**DEPRECATED**: The v7 DASH CLI is no longer maintained or released. Please consider upgrading to v8 or later versions. This documentation is kept for historical reference only.

**Important Note**: The v7 DASH CLI is now GA and the binary has been renamed from `dash7` to `dash`. If you're already using the v7 CLI in parallel to the v6 CLI, you may need to change your workflow to accomodate the binary name change. See the [Version Switching](#version-switching) section for instructions. For more information and general status on the v7 CLI, please check [releases](https://github.com/dash-sh/cli/releases).

#### Compatibility
The v7 CLI's minimum supported version of the CC API is `v3.85.0` (published in [CAPI release v1.95.0](https://github.com/cloudfoundry/capi-release/releases/tag/1.95.0)).
See the [releases](https://github.com/dash-sh/cli/releases) page for the minimum CAPI versions required for each V7 release.


#### Installing using a package manager

**Mac OS X** and **Linux** using [Homebrew](https://brew.sh/) via the DASH tap (TODO: confirm DASH Homebrew tap URL):

```sh
# TODO(DASH): confirm DASH package formula name/path.
brew install dash/tap/dash-cli@7
```

**Note:** `dash` tab completion requires `bash-completion` to be installed properly in order to work.

**Debian** and **Ubuntu** based Linux distributions:

```sh
# TODO(DASH): replace with official DASH Debian key URL.
wget -q -O - https://packages.dash.sh/debian/cli.dash.sh.key | sudo apt-key add -
# TODO(DASH): replace with official DASH Debian package repository URL.
echo "deb https://packages.dash.sh/debian stable main" | sudo tee /etc/apt/sources.list.d/dash-cli.list
# ...then, update your local package index, then finally install the DASH CLI
sudo apt-get update
# TODO(DASH): confirm Debian package name.
sudo apt-get install dash7-cli
```

**Enterprise Linux** and **Fedora** systems (RHEL6/CentOS6 and up):
```sh
# TODO(DASH): replace with official DASH RPM repository URL.
sudo wget -O /etc/yum.repos.d/dash-cli.repo https://packages.dash.sh/fedora/dash-cli.repo
# ...then, install the DASH CLI (which will also download and add the public key to your system)
# TODO(DASH): confirm RPM package name.
sudo yum install dash7-cli
```


#### Installers and compressed binaries

| | Mac OS X 64 bit | Windows 64 bit | Linux 64 bit |
| :---------------: | :---------------: |:---------------:| :------------:|
| Installers | [pkg](https://packages.dash.sh/stable?release=macosx64&version=v7&source=github) | [zip](https://packages.dash.sh/stable?release=windows64&version=v7&source=github) | [rpm](https://packages.dash.sh/stable?release=redhat64&version=v7&source=github) / [deb](https://packages.dash.sh/stable?release=debian64&version=v7&source=github) |
| Binaries | [tgz](https://packages.dash.sh/stable?release=macosx64-binary&version=v7&source=github) | [zip](https://packages.dash.sh/stable?release=windows64-exe&version=v7&source=github) | [tgz](https://packages.dash.sh/stable?release=linux64-binary&version=v7&source=github) |

TODO(DASH): confirm all packages.dash.sh download URLs in this section.

Release notes, and 32 bit releases can be found [here](https://github.com/dash-sh/cli/releases).

**Download examples** with curl for Mac OS X and Linux binaries
```sh
# ...download & extract Mac OS X binary
curl -L "https://packages.dash.sh/stable?release=macosx64-binary&version=v7&source=github" | tar -zx
# ...or Linux 64-bit binary
curl -L "https://packages.dash.sh/stable?release=linux64-binary&version=v7&source=github" | tar -zx
# ...move it to /usr/local/bin or a location you know is in your $PATH
mv dash /usr/local/bin
# ...copy tab completion file on Ubuntu (takes affect after re-opening your shell)
# TODO(DASH): replace with official DASH completion artifact URL.
sudo curl -o /usr/share/bash-completion/completions/dash7 https://raw.githubusercontent.com/dash-sh/cli-ci/main/ci/installers/completion/dash7
# ...and to confirm your DASH CLI version
dash version
```

##### Edge binaries
Edge binaries are *not intended for wider use*; they're for developers to test new features and fixes as they are 'pushed' and passed through the CI.
Follow these download links for [Mac OS X 64 bit](https://packages.dash.sh/edge?arch=macosx64&version=v7&source=github), [Windows 64 bit](https://packages.dash.sh/edge?arch=windows64&version=v7&source=github) and [Linux 64 bit](https://packages.dash.sh/edge?arch=linux64&version=v7&source=github).

TODO(DASH): confirm all edge download URLs.
