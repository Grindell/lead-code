
def is_int_palindrome(x: int) -> bool:
    if not isinstance(x, int):
        raise TypeError(f"Expected int, got {type(x).__name__}")

    if x < 0:
        return False

    original = x
    rev = 0

    while x != 0:
        d = x % 10
        rev = rev * 10 + d
        x //= 10

    return original == rev
