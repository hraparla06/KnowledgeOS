import hashlib
import importlib.util
import unittest


def pdf_fixture(text=b"KnowledgeOS"):
    stream = b"BT /F1 12 Tf 20 50 Td (" + text + b") Tj ET" if text else b""
    objects = [
        b"<< /Type /Catalog /Pages 2 0 R >>",
        b"<< /Type /Pages /Count 1 /Kids [3 0 R] >>",
        b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] "
        b"/Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
        b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
        b"<< /Length %d >>\nstream\n%s\nendstream" % (len(stream), stream),
    ]
    pdf = bytearray(b"%PDF-1.4\n")
    offsets = []
    for number, object_bytes in enumerate(objects, 1):
        offsets.append(len(pdf))
        pdf.extend(b"%d 0 obj\n%s\nendobj\n" % (number, object_bytes))
    xref = len(pdf)
    pdf.extend(b"xref\n0 6\n0000000000 65535 f \n")
    for offset in offsets:
        pdf.extend(b"%010d 00000 n \n" % offset)
    pdf.extend(b"trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n" % xref)
    return bytes(pdf)


@unittest.skipUnless(importlib.util.find_spec("pypdfium2"), "install the PDF worker extra")
class PDFExtractionTest(unittest.TestCase):
    def test_native_extraction_has_stable_locator_and_checksum(self):
        from knowledgeos_worker.pdf import extract_pdf

        payload = pdf_fixture()
        manifest = extract_pdf(payload)
        self.assertEqual(manifest, extract_pdf(payload))
        self.assertEqual(manifest.source_sha256, hashlib.sha256(payload).hexdigest())
        span, = manifest.spans
        self.assertEqual((span.page, span.text, span.ordinal), (1, "KnowledgeOS", 0))
        left, top, right, bottom = span.box
        self.assertTrue(0 <= left < right <= 1)
        self.assertTrue(0 <= top < bottom <= 1)
        self.assertEqual(manifest.ocr_pages, ())

    def test_textless_page_requests_ocr(self):
        from knowledgeos_worker.pdf import extract_pdf

        manifest = extract_pdf(pdf_fixture(b""))
        self.assertEqual(manifest.ocr_pages, (1,))
        self.assertEqual(manifest.spans, ())

    def test_page_budget_is_enforced(self):
        from knowledgeos_worker.pdf import extract_pdf

        with self.assertRaisesRegex(ValueError, "max_pages"):
            extract_pdf(pdf_fixture(), max_pages=0)
