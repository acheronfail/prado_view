import subprocess
from pathlib import Path
import tempfile
import unittest

from build_signing import read_local_env, resolve_identity


class SigningTests(unittest.TestCase):
    def test_local_configuration_and_explicit_precedence(self):
        with tempfile.TemporaryDirectory() as directory:
            repo = Path(directory)
            (repo / '.env').write_text('APPLE_TEAM_ID=AAAAAAAAAA\nAPPLE_SIGN_IDENTITY="local signer"\n')
            self.assertEqual(resolve_identity(repo, environ={}), 'local signer')
            self.assertEqual(resolve_identity(repo, environ={'APPLE_SIGN_IDENTITY': 'environment signer'}), 'environment signer')
            self.assertEqual(resolve_identity(repo, 'explicit signer', environ={}), 'explicit signer')
            (repo / '.env').write_text('APPLE_SIGN_IDENTITY="$(do-not-execute)"\n')
            self.assertEqual(read_local_env(repo / '.env')['APPLE_SIGN_IDENTITY'], '$(do-not-execute)')

    def test_team_selection_and_missing_identity_never_fall_back(self):
        with tempfile.TemporaryDirectory() as directory:
            repo = Path(directory)
            self.assertEqual(resolve_identity(repo, environ={}), '-')
            output = ('1) ' + '0' * 40 + ' "Developer ID Application: Example (AAAAAAAAAA)"\n'
                      '2) ' + '1' * 40 + ' "Apple Distribution: Example (AAAAAAAAAA)"\n')
            def identities(*args, **kwargs):
                return subprocess.CompletedProcess(args, 0, stdout=output)
            self.assertEqual(resolve_identity(repo, environ={'APPLE_TEAM_ID': 'AAAAAAAAAA'}, run=identities), '0' * 40)
            with self.assertRaises(ValueError):
                resolve_identity(repo, environ={'APPLE_TEAM_ID': 'BBBBBBBBBB'}, run=identities)
            with self.assertRaises(ValueError):
                resolve_identity(repo, environ={'APPLE_TEAM_ID': '$(invalid)'}, run=identities)


if __name__ == '__main__':
    unittest.main()
