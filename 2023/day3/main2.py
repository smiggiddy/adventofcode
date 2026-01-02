#!/usr/bin/env python
from math import prod
import re


def is_part_number(item, string, count):
    """Tests if a symbol is next to the item"""

    is_part = False

    min_index = max(item.span()[0] - 1, 0)
    max_index = min(item.span()[1] + 1, len(string) - 1)
    y_min_index = max(count - 1, 0)
    y_max_index = min(count + 1, len(test_data) - 1)


    for i in range(min_index, max_index):
        if string[min_index] == '*' and string[max_index].isnumeric() or string[max_index] == '*' and string[min_index].isnumeric():
            is_part = True

    for i in range(min_index, max_index):
        if (
            not test_data[y_min_index][i].isalnum()
            and test_data[y_min_index][i] == "*"
            or not test_data[y_max_index][i].isalnum()
            and test_data[y_max_index][i] == "*"
        ):
            print(y_max_index, i, "indexes")
            is_part = True

    return is_part

def check_adjacent(words):
    grouping = []
    gear_spans = set()

    for word in words:
        gear, num, line_number = word[0][0], word[0][1], word[0][2] 
        print(word)
        # for g in gear:
        #     if g[0].span:
        #         gear_spans.add(g[0].span())
            # print(line_number)
            # print(num)
            # print(g)

    # for gs in gear_spans:
    #     for word in words:
    #         gear, num, line_number = word[0][0], word[0][1], word[0][2] 
    #         print(word)
    #         for g in gear:
    #             if gs == g[0].span():
    #                 print(gs, g[0].span())
    #                 grouping.append([num, line_number])
    # for g in grouping:
    #     print(g)

    # print(grouping)
    # print(gear_spans)
    

def adjacent_numbers(gear):
    """Tests if a symbol is next to a number"""

    gear_cords = gear[0][0]
    count = gear[0][1]

    words = []
    to_multiply = []

    # sign dimensions
    y_min_index = max(count - 1, 0)
    y_max_index = min(count + 1, len(test_data) - 1)


    # check numbers
    for i in range(y_min_index, y_max_index + 1):
        match = re.finditer(pattern, test_data[i])
        if match:
            for word in match:
                # should I test if part number is adjacent to gear here?
                result = is_part_number(word, test_data[i], i)
                if result:
                    # print(f"{word} .... this is the word")
                    x, y = word.span()
                    print(x, y)
                    gx, gy = gear[0][0].span()
                    print(gx, gy)
                    # check_adjacent(gear, word, i)
                    if  min(gx - 1, 0) <= y <= gy or gx >= x >= gy:
                        print("testing", word.span() == (x, y))
                        words.append([(gear, word, i)])

    check_adjacent(words)

    if len(to_multiply) > 0:
        return to_multiply
        # return prod(to_multiply)
          
        # if(test_data[i][j] == '*' and word[j].isalnum()):
        #     print(word)

        # if(test_data[y_max_index][j] == '*'):
        #     adj_num = word[min_index:max_index].strip('.')
        # if(test_data[y_min_index][j] == '*' and word[j].isalnum()):
        #     adj_num = word[min_index:max_index].strip('.')


        # if string[i] and string[i].isalnum():
        #     is_part = True
        #     if string[i].isnumeric():
        #         print(string[i])
        # if (
        #     test_data[y_min_index][i].isalnum()
        #     or test_data[y_max_index][i].isalnum()
        # ):
        #     print(test_data[y_min_index][i], test_data[y_max_index][i])
        #     is_part = True


    # return is_part


data = ...

with open("./input.txt") as f:
    data = f.readlines()
    data = [line.strip() for line in data]

# test_data = data
# test_input = """
# 467..114..
# ...*......
# ..35..633.
# ......#...
# 617*.....
# .....+.58.
# ..592.....
# ......755.
# ...$.*....
# .664.598..
# """

test_input = """
.......364....
...666..%..148
......*...*...
.204.667..629.
"""
test_data = [line for line in test_input.split()]


pattern = r"[\d]+"

list_len = len(test_data)
string_len = len(test_data[0])
word_list = []
symbols = [] # [word, count]
products = []

for count, string in enumerate(test_data):
    match = re.finditer(r"\*", test_data[count])
    if match:
        for word in match:
            symbols.append([(word, count)])

for count, sym in enumerate(symbols):
    p = adjacent_numbers(sym)
    if p:
        products.append(p)


print(products)

