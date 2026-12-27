# Third-Party Notices

MyMole uses and/or bundles the following open-source software. We are grateful to all their authors and contributors.

## Bundled Runtime (Release Artifacts)

### Mole (`tw93/Mole`)
- **Repository**: https://github.com/tw93/Mole
- **License**: Varies by upstream Mole version (`MIT License` in 1.33.x; `GPL-3.0-or-later` in recent `homebrew/core` releases). The exact upstream `LICENSE` file is preserved verbatim under `MyMole.app/Contents/Resources/mole-runtime/LICENSE`.
- **Copyright**: Copyright (c) 2025 tw93
- **Usage**: Collected from the official Homebrew stable formula (`brew install mole` from `homebrew/core`, compatible with legacy `tw93/tap/mole`) at build time by `bundle-mole.sh` and bundled under `MyMole.app/Contents/Resources/mole-runtime/`, preserving its original `LICENSE` file.

## Direct Go Dependencies

### MyGo (`github.com/egoist/mygo`)
- **Repository**: https://github.com/egoist/mygo
- **License**: MIT License
- **Copyright**: Copyright (c) 2026 MyGo contributors

### purego (`github.com/ebitengine/purego`)
- **Repository**: https://github.com/ebitengine/purego
- **License**: Apache License 2.0

### `golang.org/x/sys`
- **Repository**: https://cs.opensource.google/go/x/sys
- **License**: BSD-3-Clause

## Icons

### Lucide Icons
- **Repository**: https://github.com/lucide-icons/lucide
- **License**: ISC License
- **Usage**: Inline Lucide-style SVG icon paths in `internal/ui/icons.go`.
