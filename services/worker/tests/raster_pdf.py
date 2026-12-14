"""Convert the smoke test's one-page fixture into an image-only PDF."""

import sys
import zlib

import pypdfium2


def raster_pdf(source: bytes) -> bytes:
    with pypdfium2.PdfDocument(source) as document:
        page = document[0]
        try:
            bitmap = page.render(scale=4, grayscale=True)
            try:
                width, height = bitmap.width, bitmap.height
                pixels = bytes(bitmap.buffer)
                raster = zlib.compress(b"".join(
                    pixels[y * bitmap.stride:y * bitmap.stride + width] for y in range(height)
                ))
            finally:
                bitmap.close()
        finally:
            page.close()

    commands = b"q 200 0 0 100 0 0 cm /Scan Do Q"
    objects = [
        b"<< /Type /Catalog /Pages 2 0 R >>",
        b"<< /Type /Pages /Count 1 /Kids [3 0 R] >>",
        b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] "
        b"/Resources << /XObject << /Scan 4 0 R >> >> /Contents 5 0 R >>",
        b"<< /Type /XObject /Subtype /Image /ColorSpace /DeviceGray /BitsPerComponent 8 "
        b"/Width %d /Height %d /Filter /FlateDecode /Length %d >>\nstream\n%s\nendstream"
        % (width, height, len(raster), raster),
        b"<< /Length %d >>\nstream\n%s\nendstream" % (len(commands), commands),
    ]
    pdf = bytearray(b"%PDF-1.4\n")
    offsets = []
    for number, content in enumerate(objects, 1):
        offsets.append(len(pdf))
        pdf.extend(b"%d 0 obj\n%s\nendobj\n" % (number, content))
    xref = len(pdf)
    pdf.extend(b"xref\n0 6\n0000000000 65535 f \n")
    for offset in offsets:
        pdf.extend(b"%010d 00000 n \n" % offset)
    pdf.extend(b"trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n" % xref)
    return bytes(pdf)


if __name__ == "__main__":
    sys.stdout.buffer.write(raster_pdf(sys.stdin.buffer.read()))
