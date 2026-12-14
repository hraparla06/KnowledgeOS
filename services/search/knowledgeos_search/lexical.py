"""Reference lexical ranking within a catalog-authorized generation snapshot."""

from collections import Counter
from collections.abc import Iterable, Mapping
from dataclasses import dataclass
from heapq import nsmallest
import re

_WORD = re.compile(r"[^\W_]+", re.UNICODE)


@dataclass(frozen=True)
class Evidence:
    evidence_id: str
    tenant_id: str
    collection_id: str
    generation: str
    source_version_id: str
    page: int
    text: str


def search(
    rows: Iterable[Evidence], *,
    tenant_id: str, generations: Mapping[str, str], query: str, limit: int,
) -> list[Evidence]:
    if not tenant_id or not 1 <= limit <= 100 or len(query) > 1024:
        raise ValueError("invalid search scope, query length or limit")
    terms = set(_WORD.findall(query.casefold()))
    if not terms or not generations:
        return []

    def scored():
        for row in rows:
            if row.tenant_id != tenant_id or row.collection_id not in generations:
                continue
            if row.generation != generations[row.collection_id]:
                continue
            counts = Counter(_WORD.findall(row.text.casefold()))
            score = sum(counts[term] for term in terms)
            if score:
                yield score, row

    return [row for _, row in nsmallest(
        limit, scored(), key=lambda hit: (-hit[0], hit[1].evidence_id)
    )]
