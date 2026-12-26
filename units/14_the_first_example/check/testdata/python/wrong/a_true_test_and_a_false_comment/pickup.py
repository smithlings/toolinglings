"""When the bins are collected."""

from datetime import date, timedelta

WEEKDAY = {"paper": 3, "glass": 1, "rest": 4}


def next_pickup(kind: str, day: str) -> str:
    """The next day on which this kind of bin is collected, from day on.

    >>> next_pickup("paper", "2027-06-07")
    '2027-06-11'
    """
    start = date.fromisoformat(day)
    wait = (WEEKDAY[kind] - start.weekday()) % 7
    return (start + timedelta(days=wait)).isoformat()
