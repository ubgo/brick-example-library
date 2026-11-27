# money.star: price arithmetic for <PriceTag>. A loader runs before the
# component renders, and the dict it returns becomes the component's
# props, so the template only prints what this computed.

SYMBOLS = {"USD": "$", "EUR": "€", "GBP": "£"}

def cents(amount):
    # Round half away from zero to whole cents.
    return int(amount * 100 + 0.5) if amount >= 0 else -int(-amount * 100 + 0.5)

def fmt(c, currency):
    whole = c // 100
    frac = c % 100
    pad = "0" if frac < 10 else ""
    return "%s%d.%s%d" % (SYMBOLS[currency], whole, pad, frac)

def price(input):
    p = input["props"]
    off = p["discount"]
    if off < 0 or off > 90:
        fail("discount must be between 0 and 90, got %d" % off)
    full = cents(p["amount"])
    final = full * (100 - off) // 100
    return {
        "now": fmt(final, p["currency"]),
        "was": fmt(full, p["currency"]) if off > 0 else "",
        "saving": fmt(full - final, p["currency"]) if off > 0 else "",
    }
