#!/usr/bin/env python

import click
from pathlib import Path

possible_cards = {
    card: i
    for i, card in enumerate(
        ("A", "K", "Q", "T", "9", "8", "7", "6", "5", "4", "3", "2", "J")
    )
}
possible_hands = (
    "five of a kind",
    "four of a kind",
    "full house",
    "three of a kind",
    "two pair",
    "one pair",
    "high card",
)


class Card:
    def __init__(self, card: str) -> None:
        self.card = card
        self.score = possible_cards[card]

    def __eq__(self, other) -> bool:
        if isinstance(other, str):
            return self.card == other
        if isinstance(other, self.__class__):
            return self.card == other.card
        raise TypeError(f"Can't compare Card with {other.__class__}")

    def __lt__(self, other) -> bool:
        return self.score < other.score

    def __gt__(self, other) -> bool:
        return self.score > other.score

    def __repr__(self) -> str:
        return f"Card({self.card})"

    def __str__(self) -> str:
        return self.card


class Hand:
    def __init__(self, hand: str, bid: int) -> None:
        self.hand = [Card(card) for card in list(hand)]
        self.bid = bid
        self.cards = {
            card.card: self.hand.count(card) for card in self.hand if card != "J"
        }
        self.type = self._type()
        self.type_str = possible_hands[self.type]

    def _type(self):
        jokers = self.hand.count(Card("J"))
        card_counts = sorted(self.cards.values())
        try:
            card_counts[-1] += jokers
        except IndexError:
            card_counts = [jokers]
        if card_counts[-1] == 5:
            return 0
        if card_counts[-1] == 4:
            return 1
        if card_counts[-1] == 3 and card_counts[-2] == 2:
            return 2
        if card_counts[-1] == 3:
            return 3
        if card_counts[-1] == 2 and card_counts[-2] == 2:
            return 4
        if card_counts[-1] == 2:
            return 5
        return 6

    def __eq__(self, other):
        if self.type != other.type:
            return False
        if self.hand != other.hand:
            return False
        return True

    def __lt__(self, other):
        if self.type > other.type:
            return True
        if self.type < other.type:
            return False
        if self.type == other.type:
            for card, ocard in zip(self.hand, other.hand):
                if card == ocard:
                    continue
                return card > ocard

    def __repr__(self) -> str:
        return f"Hand(\"{''.join([str(card) for card in self.hand])}\", {self.bid})"

    def __iter__(self):
        yield from self.cards


def solve(path: Path):
    hands = list()
    with open(path) as f:
        for line in f.readlines():
            hand, bid = line.split()
            hands.append(Hand(hand, int(bid)))
    hands.sort()
    total = 0
    for i, hand in enumerate(hands):
        i += 1
        total += i * hand.bid
    return total


@click.command(context_settings=dict(help_option_names=["-h", "--help"]))
@click.argument(
    "file",
    type=click.Path(dir_okay=False, readable=True, path_type=Path),
)
def cli(file):
    print(solve(file))


if __name__ == "__main__":
    cli()

