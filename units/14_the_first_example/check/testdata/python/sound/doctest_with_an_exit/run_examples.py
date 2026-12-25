"""Runs the examples, and ends with the number of those that failed."""

import doctest
import sys

import pickup

sys.exit(doctest.testmod(pickup).failed)
