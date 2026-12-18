# rystem-intelli

Install the Intelli CLI on Linux AMD64 or ARM64:

```sh
npm install --global rystem-intelli
intelli --version
rystem --help
```

The package downloads the matching official GitHub release archive during installation and checks it against that release's `SHA256SUMS`. It includes neither the llama.cpp runtime nor model weights. Run `intelli setup` to configure the local runtime and choose a model.

Supported platforms: Linux x86_64/AMD64 and aarch64/ARM64. Windows and macOS are not supported by this npm package. An Internet connection and `tar` are needed during installation.

Project and limitations: https://github.com/KeyserDSoze/Rystem.Intelli
