# Makezaa FreeHand Windows Helper

An independent Makezaa Lab helper for installing Microsoft's open-source FreeHand inside Ubuntu on WSL2. It is not a native FreeHand port, a Microsoft installer, or a way to bypass Windows confirmation. **[Windows x64 preview release](https://github.com/XDR-SAM/makezaa-freehand-windows-helper/releases/tag/v0.1.0-preview.1) is unsigned.** Windows CI verified launch, cancellation, and repeat installs on provisioned Ubuntu WSL2; a fresh Windows device’s approval/reboot path and provider sign-in were not part of that test.

## What it does

The helper asks before making changes. It reuses an existing Ubuntu WSL2 distro. If none is found, it requests permission to run Microsoft's WSL/Ubuntu setup. Windows may require a reboot, and Ubuntu may require a first-run Linux account. Reopen the helper after those prompts. It installs the pinned FreeHand 0.1.3 release from PyPI in a dedicated user-level virtual environment. It may install missing Python support through Ubuntu's package manager. Provider sign-in is separate; an administrator or a root Linux environment is not required for normal FreeHand operation. The helper does not change Windows security policy, create autorun tasks or restart the system.

Use a disposable VM for untrusted repositories. WSL2 alone is not a sandbox, and FreeHand has no built-in shell approval prompt. For the released upstream version, see the [FreeHand release notes](https://github.com/microsoft/FreeHand/releases/tag/v0.1.3) and [WSL installation guide](https://learn.microsoft.com/en-us/windows/wsl/install).

## Removal

1. Keep your own work before removing any files in this workspace. In the Ubuntu file manager or terminal, remove only `~/.local/share/makezaa/freehand/0.1.3/venv` to remove this helper's installed copy. The adjacent `demo` folder may contain your work and is not removed by this step.
2. Delete the downloaded helper. It installs no Windows service or startup task.
3. If you don't use WSL or Ubuntu for anything else, follow [Microsoft's WSL removal guidance](https://learn.microsoft.com/en-us/windows/wsl/basic-commands#unregister-or-uninstall-a-linux-distribution). Unregistering deletes the distro and its data. The helper does not do this for you. Remove optional Ubuntu packages manually only if you know nothing else depends on them.

## Build and verify

Use Go 1.27.4 or compatible. Run `go test ./...` first. On Windows, run `go build -trimpath -buildvcs=false -o Makezaa-FreeHand-Setup.exe .`. The CI configuration builds x64 and ARM64. See [Windows release checklist](RELEASE-CHECKLIST.md) for the tests still needed.

## Code signing policy

Unsigned local builds and CI artifacts are for review only. The linked public QA preview is explicitly labeled unsigned and is offered separately from any future signed build. SignPath has not signed, endorsed, or approved this project. We intend to apply to SignPath Foundation using this documented preview and test evidence. If accepted, publicly distributed builds will be tied to the repository's source and CI and approved by a project maintainer before signing. The download page will disclose the verified signing identity, version and SHA-256.

## Privacy

This helper does not add telemetry or transmit credentials. It causes the Microsoft/Ubuntu distribution services and PyPI to be contacted for setup. FreeHand itself connects to your selected model provider when you use it, subject to that provider's policies. See [Microsoft privacy](https://privacy.microsoft.com/privacystatement), [Canonical privacy](https://canonical.com/legal/data-privacy), [PyPI privacy](https://policies.python.org/pypi.org/Privacy-Notice/), and [FreeHand’s security model](https://github.com/microsoft/FreeHand/blob/v0.1.3/docs/security.md).

This helper's source is MIT-licensed; Microsoft FreeHand and Ubuntu are separate projects.
