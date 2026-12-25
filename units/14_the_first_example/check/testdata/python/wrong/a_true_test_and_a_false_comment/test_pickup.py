import unittest

from pickup import next_pickup


class Test(unittest.TestCase):
    def test_paper(self):
        self.assertEqual(next_pickup("paper", "2027-06-07"), "2027-06-10")
