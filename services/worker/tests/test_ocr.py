import unittest

from knowledgeos_worker.ocr import parse_words


class OCRTest(unittest.TestCase):
    def test_normalized_word_bounds(self):
        span = parse_words(
            "level\tleft\ttop\twidth\theight\ttext\n"
            "5\t10\t10\t20\t20\tKnowledge\n"
            "5\t35\t10\t15\t20\tOS\n",
            100, 200, 3,
        )
        self.assertEqual((span.page, span.text), (3, "Knowledge OS"))
        self.assertEqual(span.box, (0.1, 0.05, 0.5, 0.15))
