"""Noor's first program. She copied the call from the documentation."""

from pickup import next_pickup

try:
    print(next_pickup("2027-06-07", "paper"))
except ValueError as err:
    print(err)
