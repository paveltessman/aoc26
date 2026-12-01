# pyright: strict
from dataclasses import dataclass, field
from typing import Generator
from collections import defaultdict
from pathlib import Path
import heapq

INPUTPATH = Path(__file__).parent / "input.txt"

type InputStream = Generator[str, None, None]
type Freqs = defaultdict[str, int]  # {id: count}


def ids() -> InputStream:
    with open(INPUTPATH, "r") as f:
        for line in f:
            yield line.strip()


def get_freqs(ids: InputStream) -> Freqs:
    freqs: Freqs = defaultdict(int)

    for num in ids:
        freqs[num] += 1

    return freqs


def top3_mult(freqs: Freqs) -> tuple[int, int]:

    @dataclass(order=True)
    class ID:
        counter: int
        val: str = field(compare=False)

    pq: list[ID] = []

    for val, count in freqs.items():
        heapq.heappush_max(pq, ID(count, val))

    pq = [heapq.heappop_max(pq) for _ in range(len(pq))]

    most_common = int(pq[0].val) * int(pq[1].val) * int(pq[2].val)
    least_common = int(pq[-1].val) * int(pq[-2].val) * int(pq[-3].val)

    return most_common, least_common


def main():
    stream = ids()
    freqs = get_freqs(stream)
    most_common, least_common = top3_mult(freqs)
    print(most_common)
    print(least_common)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
