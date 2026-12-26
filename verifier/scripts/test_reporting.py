import unittest

from test_report import inventory, summarize


class Reports(unittest.TestCase):
    def setUp(self):
        self.plan = inventory(["p"], [{"Package": "p", "Output": "TestBasic\n"}])
        self.events = [
            {"Package": "p", "Action": "run", "Test": "TestBasic"},
            {"Package": "p", "Action": "pass", "Test": "TestBasic"},
            {"Package": "p", "Action": "pass"},
        ]

    def test_complete(self):
        self.assertEqual(summarize(self.plan, self.events, True, 0)["outcome"], "PASS")

    def test_lost_or_duplicate_events(self):
        for stream in [[], self.events[:-1], self.events[1:], self.events * 2, self.events[-1:] + self.events[:-1]]:
            self.assertEqual(summarize(self.plan, stream, False, 0)["outcome"], "FAIL")
        self.assertEqual(summarize(self.plan, self.events, False, 2)["outcome"], "FAIL")
        with self.assertRaises(ValueError):
            inventory(["p", "missing"], [{"Package": "p", "Output": "TestBasic\n"}])

    def test_skip_contract(self):
        self.events[1]["Action"] = "skip"
        self.assertEqual(summarize(self.plan, self.events, False, 0)["outcome"], "FAIL")
        self.events.insert(1, {"Action": "output", "Package": "p", "Test": "TestBasic",
                               "Output": "sandbox: isolation unavailable"})
        self.assertEqual(summarize(self.plan, self.events, False, 0)["outcome"], "PARTIAL")
        self.assertEqual(summarize(self.plan, self.events, True, 0)["outcome"], "FAIL")
