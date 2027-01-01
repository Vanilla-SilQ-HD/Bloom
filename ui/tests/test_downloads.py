"""Verify the firmware fetcher with deterministic HTTP responses."""
import io
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch
from urllib.error import HTTPError, URLError

import fixtures


class DownloadTest(unittest.TestCase):
    chunk = 1 << 20
    data = b"A" * chunk + b"B" * (chunk // 2) + b"C" * (chunk // 2) + b"END"

    def response(self, start, end):
        body = io.BytesIO(self.data[start:end + 1])
        body.status = 206
        body.headers = {"Content-Range": f"bytes {start}-{end}/{len(self.data)}"}
        return body

    def fetch(self, reply):
        with patch.object(fixtures, "urlopen", side_effect=reply), patch.object(fixtures.time, "sleep"):
            return fixtures.download(fixtures.OPENWRT, "firmware", len(self.data))

    def test_only_the_failed_range_is_split(self):
        n = self.chunk
        calls = []

        def reply(request, timeout):
            start, end = map(int, request.get_header("Range").removeprefix("bytes=").split("-"))
            calls.append((start, end))
            if (start, end) == (n, 2 * n - 1):
                raise URLError(TimeoutError())
            return self.response(start, end)

        self.assertEqual(self.fetch(reply), self.data)
        self.assertCountEqual(calls, [(0, n - 1), (2 * n, 2 * n + 2), (n, n + n // 2 - 1),
                                      (n + n // 2, 2 * n - 1)] + [(n, 2 * n - 1)] * 3)

    def test_persistent_failure_is_bounded(self):
        calls = []
        responses = []

        def down(request, timeout):
            calls.append(request.get_header("Range"))
            error = HTTPError(request.full_url, 503, "unavailable", {}, io.BytesIO())
            responses.append(error)
            self.addCleanup(error.close)
            raise error

        with self.assertRaises(HTTPError):
            self.fetch(down)
        self.assertEqual(calls, ["bytes=0-1048575"] * 3 + ["bytes=0-524287"] * 3)
        self.assertTrue(all(response.closed for response in responses))

    def test_split_cannot_accept_wrong_range_or_full_body(self):
        for status in (200, 206):
            def wrong(request, timeout):
                if request.get_header("Range") == "bytes=0-1048575":
                    raise TimeoutError()
                body = self.response(0, len(self.data) - 1)
                body.status = status
                return body

            with self.subTest(status=status), self.assertRaises(OSError):
                self.fetch(wrong)

    def test_bad_digest_is_never_cached(self):
        with TemporaryDirectory() as folder, patch.object(fixtures, "BASELINE", Path(folder)), \
                patch.object(fixtures, "PREVIOUS_FILES", {"archive": "0" * 64}), \
                patch.object(fixtures, "download", return_value=self.data):
            with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
                fixtures.stage()
            self.assertFalse(list(Path(folder).iterdir()))


if __name__ == "__main__":
    unittest.main()
