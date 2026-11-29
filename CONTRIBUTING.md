# Contributing to ContainerHive

## Maintainers wanted

This project currently has a sole maintainer: Timo Reymann. To make reviews, releases, and urgent fixes independent of
one person's availability, additional maintainers are welcome. Responsibilities are small and shared, and you discuss everything
with the maintainer before you commit to anything. Reach out to <oss@timo-reymann.de> to talk details.

Your input is welcome. The goal is to make contributing to this project as easy and transparent as possible, whether it's:

- Reporting a bug
- Discussing the current state of the code
- Submitting a fix
- Proposing new features
- Becoming a maintainer

## Development happens on GitHub
The project uses GitHub to host code, to track issues and feature requests, and to accept pull requests.

## All code changes happen through pull requests
Pull requests are the best way to propose changes to the codebase. [CircleCI](https://circleci.com/product/) runs the checks on every pull request. Pull requests are always welcome:

1. Fork the repo and create your branch from `main`.
2. If you've added code that needs tests, add them.
3. If you've changed APIs, update the documentation.
4. Ensure the tests pass.
5. Make sure your code and commit lints.
6. Open the pull request.

## Any contributions you make fall under the AGPL-3.0
In short, when you submit code changes, your submissions fall under the same [AGPL-3.0](https://github.com/ContainerHive/ContainerHive/blob/main/LICENSE) that covers the project. Feel free to contact the maintainers if that's a concern.

## Report bugs using GitHub's issues
GitHub issues track public bugs. Report a bug by opening a new issue; it's that easy.

## Write bug reports with detail, background, and sample code

**Great Bug Reports** tend to have:

- A quick summary and/or background
- Steps to reproduce
    - Be specific.
    - Give sample code if you can.
- What you expected would happen
- What actually happens
- Notes (possibly including why you think this might be happening, or stuff you tried that didn't work)

People *love* thorough bug reports. That's not a joke.

To make your life easier there is also a handy template available so feel free to use it.

> **Attention:** maintainers close tickets without steps to reproduce, without further notice.

## Keeping upstream synced inside a company network

Use `./hack/release-snapshot.sh` to publish a snapshot image from any git ref or pull request to a registry of your
choice, for example your company registry. See the [snapshot release guide](./docs/development/snapshot-release.md).

## License
By contributing, you agree to license your contributions under its [AGPL-3.0](https://github.com/ContainerHive/ContainerHive/blob/main/LICENSE).



## AI-generated contributions policy

The project accepts AI-generated contributions, but with the following important conditions:

1. **Understanding Requirement**: the human user authoring the change must have a clear conceptual understanding of what the code does and how it works.

2. **Ownership Awareness**: the human contributor must understand that they own the intellectual property rights to the result. The AI agent or tool that assisted them does not.

3. **Explicit Attribution**: the human contributor must clearly state their understanding and compliance with the preceding conditions through one of these methods:
   - Using "Co-Authored-By" attribution in the commit message
   - Explicitly mentioning in the GitHub pull request description that they used AI assistance and that they understand and take responsibility for the changes

4. **Right to Decline**: if the contribution does not clearly meet these conditions, the maintainers reserve the right to decline the pull request without further explanation.

5. **Quality Standards**: all contributions, whether AI-assisted or not, must meet the same quality standards. The maintainers evaluate them on their technical merit.

By contributing to this project, you agree to these terms and acknowledge that you are responsible for the code you submit, regardless of how you generated it.
