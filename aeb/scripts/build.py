#!/usr/bin/env python3
"""Build AEB from pinned inputs in disposable work; publish only verified outputs."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import plistlib
import shutil
import signal
import struct
import subprocess
import sys
import tempfile
import time
import zipfile

ROOT = Path(__file__).resolve().parent.parent
DIST = ROOT / "dist"
APP_NAME = "AEB2001N.app"
ZIP_NAME = "AEB2001N-portable.zip"
BUILD_VERSION = "8"


def run(arguments, **kwargs):
    return subprocess.run([str(a) for a in arguments], check=True, **kwargs)


def digest(path):
    result = hashlib.sha256()
    with Path(path).open("rb") as source:
        for block in iter(lambda: source.read(1024 * 1024), b""):
            result.update(block)
    return result.hexdigest()


def file_version(path):
    data = Path(path).read_bytes()
    signature = struct.pack("<II", 0xFEEF04BD, 0x10000)
    offset = data.find(signature)
    if offset < 0:
        raise RuntimeError(f"No Windows file version found in {path.name}.")
    ms, ls = struct.unpack_from("<II", data, offset + 8)
    return ".".join(str(n) for n in [ms >> 16, ms & 65535, ls >> 16, ls & 65535])


def select_installer(source, destination):
    if source.suffix.lower() == ".zip":
        with zipfile.ZipFile(source) as archive:
            candidates = []
            for entry in archive.infolist():
                if entry.filename.lower().endswith(".exe") and not entry.filename.startswith("__MACOSX/"):
                    data = archive.read(entry)
                    if b"Inno Setup Setup Data" in data:
                        candidates.append((entry.filename, data))
            if len(candidates) != 1:
                raise RuntimeError("Expected one Inno Setup AEB installer in the ZIP; supply the installer .exe directly if it is ambiguous.")
            destination.write_bytes(candidates[0][1])
    elif source.suffix.lower() == ".exe":
        shutil.copy2(source, destination)
    else:
        raise RuntimeError("Supply the official AEB installer .exe or its .zip archive.")
    if b"Inno Setup Setup Data" not in destination.read_bytes():
        raise RuntimeError("This is not a supported Inno Setup installer. Supply the installer, not the installed AEB program.")


def download(item, destination):
    print(f"Downloading {item['version']}…", flush=True)
    run(["/usr/bin/curl", "--fail", "--location", "--silent", "--show-error", "--retry", "3",
         "--connect-timeout", "30", "--max-time", "600", item["url"], "--output", destination])
    if digest(destination) != item["sha256"]:
        raise RuntimeError(f"Checksum mismatch for {item['version']}; no output was published.")


def unpack(archive, destination):
    destination.mkdir()
    run(["/usr/bin/tar", "-xf", archive, "-C", destination])


def unique(paths, description):
    paths = list(paths)
    if len(paths) != 1:
        raise RuntimeError(f"Expected exactly one {description}; found {len(paths)}.")
    return paths[0]


def wine_environment(prefix):
    env = {k: v for k, v in os.environ.items() if not k.startswith(("WINE", "DYLD_"))}
    env.update(WINEPREFIX=str(prefix), WINEARCH="wow64", WINEDEBUG="-all", MVK_CONFIG_LOG_LEVEL="0",
               WINEDLLOVERRIDES="mscoree,mshtml,winemenubuilder.exe=")
    return env


def stop_wine(runtime, prefix):
    if not prefix.exists():
        return
    env = wine_environment(prefix)
    for option in ["-k", "-w"]:
        try:
            subprocess.run([str(runtime / "bin/wineserver"), option], env=env,
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=20)
        except (OSError, subprocess.TimeoutExpired):
            pass


def local_user_folders(prefix):
    """Detach Wine's host-folder links before an installer can write through them."""
    for path in (prefix / "drive_c/users").rglob("*"):
        if path.is_symlink() and path.readlink().is_absolute():
            path.unlink()
            path.mkdir()


def build_patch(source, compiler, output):
    print("Building the Rosetta workaround from Wine source…", flush=True)
    with (ROOT / "support/wine/rosetta-workaround.patch").open("rb") as patch:
        run(["/usr/bin/patch", "-p1", "--forward"], cwd=source, stdin=patch, stdout=subprocess.DEVNULL)
    output.mkdir()
    tools = compiler / "bin"
    run([tools / "clang", "--target=x86_64-w64-windows-gnu", "-c", source / "dlls/wow64cpu/cpu.c",
         "-o", output / "wow64cpu.o", "-I" + str(source / "include"), "-I" + str(source / "include/msvcrt"),
         "-D__WINESRC__", "-D_WIN64", "-D__WINE_PE_BUILD", "-D_MSVCR_VER=0", "-O2", "-fno-stack-protector"])
    for name in ["ntdll", "wow64"]:
        run([tools / "llvm-dlltool", "-m", "i386:x86-64", "-d", ROOT / f"support/wine/{name}.def", "-l", output / f"{name}.lib"])
    run([tools / "lld-link", "/dll", "/entry:DllMain", "/nodefaultlib", "/base:0x7a400000", "/dynamicbase:no", "/timestamp:0",
         "/def:" + str(ROOT / "support/wine/wow64cpu.def"), "/out:" + str(output / "wow64cpu.dll"),
         output / "wow64cpu.o", output / "ntdll.lib", output / "wow64.lib"])
    return output / "wow64cpu.dll"


def log_text(path):
    if not path.exists():
        return ""
    contents = path.read_bytes()
    return contents.decode("utf-16" if contents.startswith((b"\xff\xfe", b"\xfe\xff")) else "utf-8", errors="replace")


def install_aeb(runtime, prefix, installer, patch, work):
    print("Preparing a fresh Windows environment…", flush=True)
    env = wine_environment(prefix)
    with (work / "wine.log").open("wb") as log:
        run([runtime / "bin/wine", "cmd", "/c", "ver"], env=env, stdout=log, stderr=subprocess.STDOUT, timeout=180)
        stop_wine(runtime, prefix)
        local_user_folders(prefix)
        shutil.copy2(patch, prefix / "drive_c/windows/system32/wow64cpu.dll")
        env["WINEDLLOVERRIDES"] = "wow64cpu=n;" + env["WINEDLLOVERRIDES"]
        installer_log = work / "installer.log"
        args = [str(runtime / "bin/wine"), str(installer), "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/SP-",
                r"/DIR=C:\AEB2001N", "/LOG=Z:" + str(installer_log).replace("/", "\\")]
        print("Installing AEB into the build environment…", flush=True)
        process = subprocess.Popen(args, env=env, stdout=log, stderr=subprocess.STDOUT)
        deadline = time.monotonic() + 180
        installed = False
        try:
            while time.monotonic() < deadline:
                if "Installation process succeeded." in log_text(installer_log):
                    installed = True
                    # The vendor installer auto-runs AEB after reporting success.
                    # Stop only this disposable prefix so it cannot leave a GUI or
                    # connect to a device. All installation steps are complete.
                    break
                if process.poll() is not None:
                    installed = "Installation process succeeded." in log_text(installer_log)
                    break
                time.sleep(0.1)
        finally:
            stop_wine(runtime, prefix)
            try:
                process.wait(timeout=10)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
        if not installed:
            raise RuntimeError("AEB installation did not complete.\n" + log_text(installer_log)[-5000:] + "\n" + log_text(work / "wine.log")[-3000:])
    program = unique((p for p in (prefix / "drive_c/AEB2001N").glob("*.exe") if not p.name.lower().startswith("unins")), "installed AEB executable")
    if not (program.parent / "Aeb.ico").exists():
        raise RuntimeError("The installer did not produce AEB's expected icon; this installer layout needs review.")
    return program


def prepare_seed(prefix, resources, runtime, initial_runtime):
    local_user_folders(prefix)
    profiles = [p for p in (prefix / "drive_c/users").iterdir() if p.is_dir() and p.name != "Public"]
    profile = unique(profiles, "Windows user profile")
    original_user = profile.name
    temporary = profile / "AppData/Local/Temp"
    if temporary.exists():
        shutil.rmtree(temporary)
        temporary.mkdir()
    for link in (prefix / "dosdevices").glob("com*"):
        if link.is_symlink():
            link.unlink()
    for name in ["system.reg", "user.reg", "userdef.reg"]:
        registry = prefix / name
        original_runtime_path = ("Z:" + str(initial_runtime).replace("/", "\\")).replace("\\", "\\\\")
        contents = registry.read_text().replace(original_runtime_path, "@AEB_WINE_RUNTIME@")
        registry.write_text(contents.replace(original_user, "AEBSeed"))
    if original_user != "AEBSeed":
        profile.rename(profile.with_name("AEBSeed"))
    (resources / "SeedUser.txt").write_text("AEBSeed\n")
    (prefix / ".update-timestamp").write_text(str(int((runtime / "share/wine/wine.inf").stat().st_mtime)) + "\n")
    env = dict(os.environ, COPYFILE_DISABLE="1")
    run(["/usr/bin/tar", "-czf", resources / "WinePrefix.tar.gz", "-C", prefix, "."], env=env)


def make_icon(source, output, work):
    png = work / "aeb.png"
    run(["/usr/bin/sips", "-s", "format", "png", source, "--out", png], stdout=subprocess.DEVNULL)
    chunks = []
    for kind, size in [("icp4", 16), ("icp5", 32), ("icp6", 64), ("ic07", 128), ("ic08", 256), ("ic09", 512), ("ic10", 1024)]:
        resized = work / f"icon-{size}.png"
        run(["/usr/bin/sips", "-z", size, size, png, "--out", resized], stdout=subprocess.DEVNULL)
        data = resized.read_bytes()
        chunks.append(kind.encode("ascii") + struct.pack(">I", len(data) + 8) + data)
    contents = b"".join(chunks)
    output.write_bytes(b"icns" + struct.pack(">I", len(contents) + 8) + contents)


def write_plist(path, **items):
    path.write_bytes(plistlib.dumps(items))


def assemble(app, runtime, source, prefix, program, patch, version, compiler, work, provenance):
    resources = app / "Contents/Resources"
    macos = app / "Contents/MacOS"
    resources.mkdir(parents=True)
    macos.mkdir()
    print("Building the universal macOS launcher…", flush=True)
    slices = []
    for architecture in ["arm64", "x86_64"]:
        binary = work / ("launcher-" + architecture)
        run(["/usr/bin/xcrun", "swiftc", "-swift-version", "5", "-O", "-target", architecture + "-apple-macosx15.0",
             "-module-cache-path", work / "ModuleCache", "-framework", "AppKit", ROOT / "AEBLauncher.swift", "-o", binary])
        slices.append(binary)
    run(["/usr/bin/xcrun", "lipo", "-create", *slices, "-output", macos / "AEB2001N"])
    bundled_runtime = resources / "WineRuntime"
    shutil.copytree(runtime, bundled_runtime, symlinks=True)
    for name in ["winedmo.so", "winegstreamer.so"]:
        (bundled_runtime / "lib/wine/x86_64-unix" / name).unlink(missing_ok=True)
    identity = "fail.acheron.aeb2001n.wine" + ("" if version == "8.0.0.33" else ".v" + version.replace(".", "-"))
    loader = bundled_runtime / "lib/wine/x86_64-unix/wine"
    run([sys.executable, ROOT / "brand-wine-loader.py", loader, "--bundle-id", identity, "--app-version", version])
    run(["/usr/bin/codesign", "--force", "--sign", "-", loader])
    shutil.copy2(patch, resources / "wow64cpu.dll")
    (resources / "AEBExecutable.txt").write_text("C:\\AEB2001N\\" + program.name + "\n")
    prepare_seed(prefix, resources, bundled_runtime, runtime)
    make_icon(program.parent / "Aeb.ico", resources / "AEB.icns", work)
    notices = resources / "Notices"
    notices.mkdir()
    shutil.copy2(source / "COPYING.LIB", notices / "Wine-LGPL.txt")
    shutil.copy2(ROOT / "support/wine/rosetta-workaround.patch", notices)
    shutil.copy2(ROOT / "brand-wine-loader.py", notices)
    shutil.copy2(ROOT / "README.md", resources / "Setup notes.md")
    provenance["aeb_version"] = version
    provenance["xcode"] = subprocess.check_output(["/usr/bin/xcrun", "swiftc", "--version"], stderr=subprocess.STDOUT, text=True).strip()
    provenance["patched_dll_sha256"] = digest(patch)
    (resources / "build-info.json").write_text(json.dumps(provenance, indent=2) + "\n")
    write_plist(app / "Contents/Info.plist", CFBundleName="AEB2001N", CFBundleDisplayName="AEB2001N",
                CFBundleIdentifier="fail.acheron.aeb2001n", CFBundleExecutable="AEB2001N", CFBundlePackageType="APPL",
                CFBundleShortVersionString=version, CFBundleVersion=BUILD_VERSION, CFBundleIconFile="AEB.icns",
                LSMinimumSystemVersion="15.0", NSHighResolutionCapable=True, LSUIElement=True)
    helper = app / "Contents/Helpers/AEB2001N.app"
    helper_macos = helper / "Contents/MacOS"
    helper_resources = helper / "Contents/Resources"
    helper_macos.mkdir(parents=True)
    helper_resources.mkdir()
    executable = helper_macos / "AEB2001N"
    loader.rename(executable)
    loader.symlink_to(os.path.relpath(executable, loader.parent))
    (helper_macos / "ntdll.so").symlink_to(os.path.relpath(loader.parent / "ntdll.so", helper_macos))
    shutil.copy2(resources / "AEB.icns", helper_resources / "AEB.icns")
    write_plist(helper / "Contents/Info.plist", CFBundleName="AEB2001N", CFBundleDisplayName="AEB2001N",
                CFBundleIdentifier=identity, CFBundleExecutable="AEB2001N", CFBundlePackageType="APPL",
                CFBundleVersion=BUILD_VERSION, CFBundleShortVersionString=version, CFBundleIconFile="AEB.icns",
                NSHighResolutionCapable=True, LSUIElement=True)
    for bundle in [helper, app]:
        run(["/usr/bin/codesign", "--force", "--sign", "-", bundle])
    return bundled_runtime


def verify(app, archive=None):
    run(["/usr/bin/codesign", "--verify", "--strict", app])
    run([sys.executable, ROOT / "audit-app.py", app])
    if archive is not None:
        with zipfile.ZipFile(archive) as package:
            bad_file = package.testzip()
            if bad_file:
                raise RuntimeError(f"Corrupt ZIP entry: {bad_file}")


def publish(app, archive, work):
    incoming = work / "deliverables"
    incoming.mkdir()
    app.rename(incoming / APP_NAME)
    archive.rename(incoming / ZIP_NAME)
    previous = work / "previous-dist"
    if DIST.is_symlink():
        raise RuntimeError("Refusing to replace a symlinked dist directory.")
    processes = subprocess.run(["/bin/ps", "-axo", "command="], capture_output=True, text=True, check=True).stdout
    if any(line.startswith(str(DIST) + "/") for line in processes.splitlines()):
        raise RuntimeError("Quit the application running from dist/ before rebuilding it.")
    try:
        if DIST.exists():
            DIST.rename(previous)
        incoming.rename(DIST)
    except BaseException:
        if previous.exists() and not DIST.exists():
            previous.rename(DIST)
        raise


def build(input_path):
    if sys.platform != "darwin":
        raise RuntimeError("This build requires macOS, Xcode command-line tools, and Rosetta on Apple Silicon.")
    for tool in ["swiftc", "lipo"]:
        run(["/usr/bin/xcrun", "--find", tool], stdout=subprocess.DEVNULL)
    source_input = Path(input_path).expanduser()
    if not source_input.is_absolute():
        source_input = Path(os.environ.get("AEB_INVOCATION_DIR", os.getcwd())) / source_input
    source_input = source_input.resolve(strict=True)
    inputs = json.loads((ROOT / "build-inputs.json").read_text())
    with tempfile.TemporaryDirectory(prefix=".aeb-build-", dir=ROOT) as temporary:
        work = Path(temporary)
        (work / ".builder-pid").write_text(str(os.getpid()))
        installer = work / "AEB-setup.exe"
        select_installer(source_input, installer)
        version = file_version(installer)
        print(f"Building AEB {version} from {source_input.name}", flush=True)
        extracted = {}
        for name in ["wine_runtime", "wine_source", "toolchain"]:
            archive = work / (name + ".tar")
            download(inputs[name], archive)
            extracted[name] = work / name
            unpack(archive, extracted[name])
        runtime = unique(extracted["wine_runtime"].glob("*.app/Contents/Resources/wine"), "Wine runtime")
        source = unique(extracted["wine_source"].glob("wine-*/dlls/wow64cpu/cpu.c"), "Wine source").parents[2]
        compiler = unique(extracted["toolchain"].glob("*/bin/clang"), "LLVM-mingw compiler").parent.parent
        run([runtime / "bin/wine", "--version"], stdout=subprocess.DEVNULL)
        patch = build_patch(source, compiler, work / "patch")
        prefix = work / "prefix"
        test_prefixes = []
        try:
            program = install_aeb(runtime, prefix, installer, patch, work)
            if file_version(program) != version:
                raise RuntimeError("The installed AEB version differs from its installer version.")
            app = work / APP_NAME
            provenance = {"inputs": inputs, "installer_name": source_input.name,
                          "installer_sha256": digest(installer), "supplied_file_sha256": digest(source_input)}
            bundled_runtime = assemble(app, runtime, source, prefix, program, patch, version, compiler, work, provenance)
            verify(app)
            print("Testing a fresh 32-bit Windows environment for both launcher architectures…", flush=True)
            for architecture in ["arm64", "x86_64"] if os.uname().machine == "arm64" else ["x86_64"]:
                test_data = work / ("test-" + architecture)
                test_prefixes.append((runtime, test_data / "wineprefix"))
                env = dict(os.environ, AEB_BUILD_TEST_DATA=str(test_data))
                run(["/usr/bin/arch", "-" + architecture, app / "Contents/MacOS/AEB2001N", "--portable-smoke-test"],
                    env=env, cwd=work, timeout=180)
                stop_wine(bundled_runtime, test_data / "wineprefix")
            archive = work / ZIP_NAME
            run(["/usr/bin/ditto", "-c", "-k", "--keepParent", app, archive])
            verify(app, archive)
            publish(app, archive, work)
        finally:
            for test_runtime, test_prefix in test_prefixes:
                stop_wine(test_runtime, test_prefix)
            stop_wine(runtime, prefix)
        print(f"Built dist/{APP_NAME} and dist/{ZIP_NAME} ({(DIST / ZIP_NAME).stat().st_size / 1e6:.1f} MB).", flush=True)
    print("Removed temporary downloads, source, compiler files, Wine prefixes, logs, and module caches.")


def clean():
    for path in ROOT.glob(".aeb-build-*"):
        if path.is_dir() and not path.is_symlink():
            marker = path / ".builder-pid"
            if not marker.exists():
                raise RuntimeError(f"Refusing to remove unrecognized work directory {path.name}.")
            pid = int(marker.read_text())
            try:
                os.kill(pid, 0)
            except ProcessLookupError:
                shutil.rmtree(path)
            except PermissionError:
                raise RuntimeError(f"Cannot verify whether build process {pid} is running; refusing to clean its work.")
            else:
                raise RuntimeError(f"Build process {pid} is still running; refusing to clean its work.")
    if DIST.is_symlink():
        raise RuntimeError("Refusing to clean a symlinked dist directory.")
    if DIST.exists():
        shutil.rmtree(DIST)
    print("Removed dist/. Installed environments and ECU files were not touched.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("build").add_argument("installer", help="official Windows AEB installer .exe or .zip")
    commands.add_parser("check")
    commands.add_parser("clean")
    args = parser.parse_args()
    def interrupted(signum, frame):
        raise KeyboardInterrupt
    signal.signal(signal.SIGTERM, interrupted)
    try:
        if args.command == "build":
            build(args.installer)
        elif args.command == "check":
            verify(DIST / APP_NAME, DIST / ZIP_NAME)
        else:
            clean()
    except KeyboardInterrupt:
        print("Build interrupted; temporary work was cleaned up.", file=sys.stderr)
        return 130
    except (OSError, RuntimeError, subprocess.SubprocessError, zipfile.BadZipFile) as error:
        print(f"Build failed: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
