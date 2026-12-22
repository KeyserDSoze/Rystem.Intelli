# rystem-intelli

Install the Intelli CLI on Linux, macOS or Windows (AMD64 or ARM64):

```sh
npm install --global rystem-intelli
intelli --version
rystem --help
```

The package downloads the matching official GitHub release archive during installation and checks it against that release's `SHA256SUMS`. It includes neither the llama.cpp runtime nor model weights. Run `intelli setup` to configure the local runtime and choose a model.

Supported platforms: Linux, macOS and Windows on x86_64/AMD64 and ARM64 (there is no prebuilt macOS Intel runtime for `intelli setup`; the CLI itself runs). Install from a normal, non-elevated terminal. An Internet connection and `tar` (included in macOS and Windows 10+) are needed during installation.

Project and limitations: https://github.com/KeyserDSoze/Rystem.Intelli
