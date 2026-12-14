"""Verify the candidate FAISS and PDFium bindings with synthetic inputs."""

import faiss
import numpy as np
import pypdfium2


def check_faiss() -> None:
    index = faiss.IndexFlatL2(2)
    index.add(np.array([[0.0, 0.0], [3.0, 4.0]], dtype=np.float32))
    distances, matches = index.search(np.array([[0.0, 0.0]], dtype=np.float32), 2)
    np.testing.assert_array_equal(matches, [[0, 1]])
    np.testing.assert_allclose(distances, [[0.0, 25.0]])


def check_pdfium() -> None:
    stream = b"BT /F1 12 Tf 20 50 Td (KnowledgeOS) Tj ET"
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
    for number, content in enumerate(objects, 1):
        offsets.append(len(pdf))
        pdf.extend(b"%d 0 obj\n%s\nendobj\n" % (number, content))
    xref = len(pdf)
    pdf.extend(b"xref\n0 %d\n0000000000 65535 f \n" % (len(objects) + 1))
    for offset in offsets:
        pdf.extend(b"%010d 00000 n \n" % offset)
    pdf.extend(
        b"trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n"
        % (len(objects) + 1, xref)
    )
    with pypdfium2.PdfDocument(bytes(pdf)) as document:
        assert len(document) == 1
        page = document[0]
        try:
            text_page = page.get_textpage()
            try:
                assert text_page.get_text_range().strip() == "KnowledgeOS"
            finally:
                text_page.close()
        finally:
            page.close()


if __name__ == "__main__":
    check_faiss()
    check_pdfium()
    print("FAISS nearest-neighbor and PDFium text extraction passed.")
