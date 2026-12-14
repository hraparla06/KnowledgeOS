"""Extract bounded native PDF evidence in a worker process."""

import hashlib
from threading import Lock

from .evidence import PDFManifest, PDFSpan

MAX_PDF_BYTES = 20 * 1024 * 1024
_PDFIUM_LOCK = Lock()


def extract_pdf(
    payload: bytes,
    *,
    max_pages: int = 200,
    max_bytes: int = MAX_PDF_BYTES,
    max_page_characters: int = 50_000,
    ocr_executable: str | None = None,
) -> PDFManifest:
    if max_pages < 1:
        raise ValueError("max_pages must be positive")
    if max_page_characters < 1:
        raise ValueError("max_page_characters must be positive")
    if not payload or len(payload) > max_bytes:
        raise ValueError("PDF is empty or exceeds the byte limit")

    import pypdfium2

    spans = []
    ocr_pages = []
    with _PDFIUM_LOCK, pypdfium2.PdfDocument(payload) as document:
        if len(document) > max_pages:
            raise ValueError("PDF exceeds max_pages")
        for index in range(len(document)):
            page = document[index]
            try:
                span = _page_span(page, index + 1, max_page_characters)
                if span is None and ocr_executable:
                    from .ocr import extract_ocr

                    span = extract_ocr(page, index + 1, ocr_executable)
            finally:
                page.close()
            if span is None:
                ocr_pages.append(index + 1)
            else:
                spans.append(span)
    return PDFManifest(hashlib.sha256(payload).hexdigest(), tuple(spans), tuple(ocr_pages))


def _page_span(page, page_number: int, max_characters: int) -> PDFSpan | None:
    origin_x, origin_y, end_x, end_y = page.get_bbox()
    width = end_x - origin_x
    height = end_y - origin_y
    if width <= 0 or height <= 0:
        raise ValueError("invalid PDF page dimensions")

    text_page = page.get_textpage()
    try:
        character_count = text_page.count_chars()
        if character_count > max_characters:
            raise ValueError("PDF page exceeds the character limit")
        text = text_page.get_text_range(0, character_count).strip() if character_count else ""
        if not text:
            return None
        rectangles = [text_page.get_rect(i) for i in range(text_page.count_rects())]
    finally:
        text_page.close()

    if not rectangles:
        return None
    left = max(origin_x, min(rect[0] for rect in rectangles))
    bottom = max(origin_y, min(rect[1] for rect in rectangles))
    right = min(end_x, max(rect[2] for rect in rectangles))
    top = min(end_y, max(rect[3] for rect in rectangles))
    if right <= left or top <= bottom:
        return None
    return PDFSpan(
        page_number, 0, text,
        ((left - origin_x) / width, (end_y - top) / height,
         (right - origin_x) / width, (end_y - bottom) / height),
    )
