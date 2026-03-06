### Downloading the latest V6 DASH CLI

**DEPRECATED**: The v6 DASH CLI is no longer maintained or released. Please consider upgrading to v8 or later versions. This documentation is kept for historical reference only.

#### Installing using a package manager

**Mac OS X** and **Linux** using [Homebrew](https://brew.sh/) via the DASH tap (TODO: confirm DASH Homebrew tap URL):

```sh
# TODO(DASH): confirm DASH package formula name/path.
brew install dash/tap/dash-cli@6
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
sudo apt-get install dash-cli
```

**Enterprise Linux** and **Fedora** systems (RHEL6/CentOS6 and up):
```sh
# TODO(DASH): replace with official DASH RPM repository URL.
sudo wget -O /etc/yum.repos.d/dash-cli.repo https://packages.dash.sh/fedora/dash-cli.repo
# ...then, install the DASH CLI (which will also download and add the public key to your system)
# TODO(DASH): confirm RPM package name.
sudo yum install dash-cli
```

#### Installers and compressed binaries


| | Mac OS X 64 bit | Windows 64 bit | Linux 64 bit |
| :---------------: | :---------------: |:---------------:| :------------:|
| Installers | [pkg](https://packages.dash.sh/stable?release=macosx64&source=github&version=v6) | [zip](https://packages.dash.sh/stable?release=windows64&source=github&version=v6) | [rpm](https://packages.dash.sh/stable?release=redhat64&source=github&version=v6) / [deb](https://packages.dash.sh/stable?release=debian64&source=github&version=v6) |
| Binaries | [tgz](https://packages.dash.sh/stable?release=macosx64-binary&source=github&version=v6) | [zip](https://packages.dash.sh/stable?release=windows64-exe&source=github&version=v6) | [tgz](https://packages.dash.sh/stable?release=linux64-binary&source=github&version=v6) |

TODO(DASH): confirm all packages.dash.sh download URLs in this section.

Release notes, and 32 bit releases can be found [here](https://github.com/dash-sh/cli/releases).

**Download examples** with curl for Mac OS X and Linux binaries
```sh
# ...download & extract Mac OS X binary
curl -L "https://packages.dash.sh/stable?release=macosx64-binary&source=github&version=v6" | tar -zx
# ...or Linux 64-bit binary
curl -L "https://packages.dash.sh/stable?release=linux64-binary&source=github&version=v6" | tar -zx
# ...move it to /usr/local/bin or a location you know is in your $PATH
mv dash /usr/local/bin
# ...copy tab completion file on Ubuntu (takes affect after re-opening your shell)
# TODO(DASH): replace with official DASH completion artifact URL.
sudo curl -o /usr/share/bash-completion/completions/dash https://raw.githubusercontent.com/dash-sh/cli-ci/main/ci/installers/completion/dash
# ...and to confirm your DASH CLI version
dash version
```

##### Edge binaries
Edge binaries are *not intended for wider use*; they're for developers to test new features and fixes as they are 'pushed' and passed through the CI.
Follow these download links for [Mac OS X 64 bit](https://packages.dash.sh/edge?arch=macosx64&source=github&version=v6), [Windows 64 bit](https://packages.dash.sh/edge?arch=windows64&source=github&version=v6) and [Linux 64 bit](https://packages.dash.sh/edge?arch=linux64&source=github&version=v6).

TODO(DASH): confirm all edge download URLs.
