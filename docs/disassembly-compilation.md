# Golden Sun Disassembly Relocated Compilation Guide

This document details how to compile the [Golden Sun disassembly repository](https://github.com/gsret/goldensun) to run at the relocated base address of `0x09000000` (required for Phase A Option 2).

---

## 1. Prerequisites

1. A copy of the original Golden Sun (USA) ROM file named `baserom.gba`.
   - SHA1 Checksum: `5c4695205413df7db52b9a184815a07783999971`
2. Either **Docker** installed and running (recommended) OR a native **devkitARM / devkitPRO** toolchain.

---

## 2. Option A: Compiling via Docker (Recommended)

Using Docker avoids having to install the GBA compiler toolchain natively on your host machine.

### Steps
1. Clone the disassembly repository:
   ```bash
   git clone https://github.com/gsret/goldensun.git
   cd goldensun
   ```
2. Place your `baserom.gba` in the root of the cloned directory.
3. Modify the memory origins in the linker scripts (`.ld`) to point to `0x09000000`. You must update:
   - `goldensun.ld`
   - `stage1.ld`
   - `overlays/rom_0/overlay.ld` (and any other active overlay scripts)
   
   Change the ROM origin line in the `MEMORY` block from:
   ```ld
   rom (rx) : ORIGIN = 0x08000000, LENGTH = 8M
   ```
   to:
   ```ld
   rom (rx) : ORIGIN = 0x09000000, LENGTH = 8M
   ```
4. Run the compilation inside the `devkitpro/devkitarm` container. Because `/opt/devkitpro/devkitARM/bin` is not on the default container PATH, prepend the toolchain bin folders to the PATH environment variable:
   ```powershell
   docker run --rm -v ${PWD}:/source -w /source -e PATH=/opt/devkitpro/devkitARM/bin:/opt/devkitpro/tools/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin devkitpro/devkitarm make
   ```
5. After compilation finishes, verify the generated `goldensun.elf` file has its code symbols mapped to the `0x09XXXXXX` range:
   ```bash
   # Prepend binary path if using container, or run natively:
   arm-none-eabi-nm goldensun.elf | grep -i "_call_via_lr"
   ```
   It should return:
   ```text
   0900731c T _call_via_lr
   ```
6. The compiled GBA file `goldensun.gba` is now relocated and ready to be merged at offset 16MB in the 32MB dual-ROM layout.

---

## 3. Option B: Native GBA Toolchain Setup

If you prefer to build without Docker, you must configure devkitARM natively.

### Windows (devkitPRO Updater)
1. Download and run the official [devkitPro Windows Installer](https://github.com/devkitPro/installer/releases).
2. Choose **GBA Development** during selection (which installs `devkitARM` and standard tools).
3. Ensure the environment variables are set:
   - `DEVKITPRO` points to `/opt/devkitpro` (or the installation path, e.g. `C:\devkitPro`)
   - `DEVKITARM` points to `/opt/devkitpro/devkitARM` (or `C:\devkitPro\devkitARM`)
4. Add devkitARM's binaries to your system PATH:
   - Windows: Add `C:\devkitPro\devkitARM\bin` and `C:\devkitPro\tools\bin` to user PATH.
5. Place `baserom.gba` in the cloned repo, modify the `.ld` scripts as shown in Option A, and run:
   ```bash
   make
   ```

### Linux / macOS
1. Install devkitPro tools using the [pacman packages system](https://devkitpro.org/wiki/devkitPro_pacman) for devkitPro.
2. Install the gba group:
   ```bash
   sudo dkp-pacman -S gba-dev
   ```
3. Set your shell profile variables:
   ```bash
   export DEVKITPRO=/opt/devkitpro
   export DEVKITARM=$DEVKITPRO/devkitARM
   export PATH=$DEVKITARM/bin:$DEVKITPRO/tools/bin:$PATH
   ```
4. Place `baserom.gba` in the root of the cloned repo, edit the linker files, and run:
   ```bash
   make
   ```
