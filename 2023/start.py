#!/usr/bin/env python

def load_file(file):
    """
    :returns file data by reading lines
    """

    with open(file) as f:
        data = f.readlines()

    return data


if __name__ == "__main__":
    data = load_file("./input.txt")
    # data = load_file("./test_input.txt")

