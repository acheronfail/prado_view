import importlib.util
from contextlib import redirect_stdout
import io
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest import mock
import zipfile

spec = importlib.util.spec_from_file_location("aeb_builder", Path(__file__).resolve().parents[1] / "scripts/build.py")
builder = importlib.util.module_from_spec(spec)
spec.loader.exec_module(builder)


class BuildSafetyTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        self.dist = self.root / "dist"
        self.root_patch = mock.patch.object(builder, "ROOT", self.root)
        self.dist_patch = mock.patch.object(builder, "DIST", self.dist)
        self.root_patch.start()
        self.dist_patch.start()
        self.addCleanup(self.root_patch.stop)
        self.addCleanup(self.dist_patch.stop)

    def old_outputs(self):
        app = self.dist / builder.APP_NAME
        app.mkdir(parents=True)
        (app / "existing").write_text("previous working app")
        (self.dist / builder.ZIP_NAME).write_bytes(b"previous archive")

    def test_zip_member_names_cannot_escape_the_selected_destination(self):
        archive = self.root / "installer.zip"
        contents = b"MZ Inno Setup Setup Data test fixture"
        with zipfile.ZipFile(archive, "w") as package:
            package.writestr("../../escaped-setup.exe", contents)
        work = self.root / "work"
        work.mkdir()
        target = work / "installer.exe"
        builder.select_installer(archive, target)
        self.assertEqual(target.read_bytes(), contents)
        self.assertEqual(list(work.iterdir()), [target])
        self.assertFalse((self.root.parent / "escaped-setup.exe").exists())

    def test_ambiguous_zip_preserves_existing_destination(self):
        archive = self.root / "installer.zip"
        with zipfile.ZipFile(archive, "w") as package:
            for name in ["setup.exe", "another-setup.exe"]:
                package.writestr(name, b"MZ Inno Setup Setup Data")
        target = self.root / "installer.exe"
        target.write_bytes(b"keep me")
        with self.assertRaises(RuntimeError):
            builder.select_installer(archive, target)
        self.assertEqual(target.read_bytes(), b"keep me")

    def test_detaching_host_links_preserves_host_ecu_files(self):
        host = self.root / "personal-documents"
        host.mkdir()
        (host / "saved.ml8").write_bytes(b"ECU configuration")
        prefix = self.root / "prefix"
        profile = prefix / "drive_c/users/test"
        profile.mkdir(parents=True)
        (profile / "Documents").symlink_to(host, target_is_directory=True)
        builder.local_user_folders(prefix)
        self.assertFalse((profile / "Documents").is_symlink())
        self.assertTrue((profile / "Documents").is_dir())
        self.assertEqual((host / "saved.ml8").read_bytes(), b"ECU configuration")

    def test_clean_refuses_active_build_without_removing_outputs(self):
        self.old_outputs()
        work = self.root / ".aeb-build-active"
        work.mkdir()
        (work / ".builder-pid").write_text(str(os.getpid()))
        with mock.patch.object(builder.os, "kill", return_value=None):
            with self.assertRaisesRegex(RuntimeError, "still running"):
                builder.clean()
        self.assertTrue(work.exists())
        self.assertEqual((self.dist / builder.ZIP_NAME).read_bytes(), b"previous archive")

    def test_clean_removes_abandoned_work_but_not_installed_user_data(self):
        self.old_outputs()
        work = self.root / ".aeb-build-abandoned"
        work.mkdir()
        (work / ".builder-pid").write_text("123")
        installed = self.root / "Application Support/AEB2001N/saved.ml8"
        installed.parent.mkdir(parents=True)
        installed.write_bytes(b"ECU configuration")
        with mock.patch.object(builder.os, "kill", side_effect=ProcessLookupError):
            with redirect_stdout(io.StringIO()):
                builder.clean()
        self.assertFalse(work.exists())
        self.assertFalse(self.dist.exists())
        self.assertEqual(installed.read_bytes(), b"ECU configuration")

    def test_publish_failure_rolls_back_both_previous_outputs(self):
        self.old_outputs()
        work = self.root / "work"
        work.mkdir()
        app = work / builder.APP_NAME
        app.mkdir()
        (app / "new").write_text("replacement app")
        archive = work / builder.ZIP_NAME
        archive.write_bytes(b"replacement archive")
        original_rename = Path.rename

        def fail_new_dist(path, target):
            if path == work / "deliverables":
                raise OSError("simulated publication failure")
            return original_rename(path, target)

        with mock.patch.object(builder.subprocess, "run", return_value=subprocess.CompletedProcess([], 0, stdout="")):
            with mock.patch.object(Path, "rename", fail_new_dist):
                with self.assertRaisesRegex(OSError, "publication failure"):
                    builder.publish(app, archive, work)
        self.assertEqual((self.dist / builder.APP_NAME / "existing").read_text(), "previous working app")
        self.assertEqual((self.dist / builder.ZIP_NAME).read_bytes(), b"previous archive")


if __name__ == "__main__":
    unittest.main()
