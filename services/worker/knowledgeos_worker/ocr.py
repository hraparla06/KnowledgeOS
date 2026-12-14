"""Run local OCR on a bounded grayscale PDF page."""

import csv
import io
import math
import subprocess

from .evidence import PDFSpan


def extract_ocr(page, page_number: int, executable: str) -> PDFSpan | None:
    width, height = page.get_size()
    if not math.isfinite(width * height) or width <= 0 or height <= 0:
        raise ValueError("invalid OCR page dimensions")
    scale = min(2.5, 3000 / max(width, height))
    bitmap = page.render(scale=scale, grayscale=True)
    try:
        columns, rows = bitmap.width, bitmap.height
        pixels = bytes(bitmap.buffer)
        image = f"P5\n{columns} {rows}\n255\n".encode("ascii") + b"".join(
            pixels[y * bitmap.stride:y * bitmap.stride + columns] for y in range(rows)
        )
    finally:
        bitmap.close()

    result = subprocess.run(
        [executable, "stdin", "stdout", "-l", "eng", "tsv"],
        input=image, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
        timeout=12, check=True,
    )
    return parse_words(result.stdout.decode("utf-8"), columns, rows, page_number)


def parse_words(tsv: str, width: int, height: int, page: int) -> PDFSpan | None:
    words = []
    boxes = []
    for row in csv.DictReader(io.StringIO(tsv), delimiter="\t", quoting=csv.QUOTE_NONE):
        text = (row.get("text") or "").strip()
        if row.get("level") != "5" or not text:
            continue
        x, y, w, h = (int(row[key]) for key in ("left", "top", "width", "height"))
        left, top, right, bottom = max(0, x), max(0, y), min(width, x + w), min(height, y + h)
        if right > left and bottom > top:
            boxes.append((left, top, right, bottom))
            words.append(text)
    if not words:
        return None
    coordinates = (
        min(box[0] for box in boxes) / width, min(box[1] for box in boxes) / height,
        max(box[2] for box in boxes) / width, max(box[3] for box in boxes) / height,
    )
    return PDFSpan(page, 0, " ".join(words), coordinates)
