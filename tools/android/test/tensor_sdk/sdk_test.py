"""Exercise the Google Tensor SDK's Linux host discovery API."""

import ctypes
import os
import pathlib
import unittest

import ai_edge_litert_sdk_google_tensor as sdk


class _SdkTest(unittest.TestCase):
    """Check that the imported SDK discovers its own optional compiler."""

    def test_discovery(self) -> None:
        """Resolve the compiler from the SDK package, including under Bazel runfiles."""
        package: pathlib.Path = pathlib.Path(sdk.__file__).parent
        compiler: pathlib.Path = (
            package / "data" / "liblitert_plugin_compiler.so"
        )
        if os.environ.get("REQUIRE_TENSOR_COMPILER") == "1":
            self.assertTrue(
                compiler.is_file(), "The Google Tensor compiler is missing"
            )
            ctypes.CDLL(str(compiler))
        self.assertTrue((package / "TERMS_OF_USE.md").is_file())
        path: pathlib.Path | None = sdk.get_sdk_path()
        if compiler.is_file():
            self.assertIsNotNone(path)
            self.assertTrue((path / compiler.name).samefile(compiler))
        else:
            self.assertIsNone(path)
        self.assertEqual(sdk.path_to_sdk_libs(), path)


if __name__ == "__main__":
    unittest.main()
