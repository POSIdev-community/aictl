# Minimal Python source so AIE language detection keeps Python
# (required while RaceConditionDetection is enabled in aiproj 1.12).


def race_sample(value: int) -> int:
    return value + 1
