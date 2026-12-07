# Windows release checklist

Current build status: Go unit tests passed on Linux with mocked Windows calls. Windows x64 and ARM64 PE files were built. This is not evidence of a full Windows install.

Before offering a download:
- Test the exact candidate on a clean disposable Windows 11 VM with hardware virtualization for WSL2.
- Test fresh WSL, existing Ubuntu WSL2, Ubuntu WSL1 left untouched, a canceled elevation prompt, restart/first-run resume, and repeat install.
- Confirm package version and non-root execution. Test clean uninstall while preserving user work and other distros.
- Document limitations, the preview's source revision, and SHA-256; do not link any unsigned review build as the site's signed download.
- Meet the free signing provider's release, open-source, ownership, MFA, approval, and disclosure conditions.
- After approval and signing, verify the exact downloaded EXE with Windows SignTool and check the publisher and timestamp; then link that file from Makezaa.
