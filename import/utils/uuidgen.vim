vim9script

# I stole this code from AI:)) Hope it works correctly.
# Generate a random hex string of length n
def RandHex(n: number): string
    var hex = ''
    for _ in range(n)
        hex ..= printf('%x', rand() % 16)
    endfor
    return hex
enddef


# Generate a v4 UUID
export def GenerateUuid4(): string
    # Format: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
    var time_low = RandHex(8)
    var time_mid = RandHex(4)

    # Version 4: Set the 13th character to '4'
    var time_hi_and_version = '4' .. RandHex(3)

    # Variant: Set the 17th character to '8', '9', 'a', or 'b'
    var clock_seq_and_variant = printf('%x', 8 + (rand() % 4)) .. RandHex(3)

    var node = RandHex(12)

    return printf('%s-%s-%s-%s-%s',
        time_low,
        time_mid,
        time_hi_and_version,
        clock_seq_and_variant,
        node
    )
enddef


export def IsValidUuid4(uuid: string): bool
    # Matches: xxxxxxxx-xxxx-4xxx-[89ab]xxx-xxxxxxxxxxxx (case-insensitive)
    var pattern = '^\c\x\{8\}-\x\{4\}-4\x\{3\}-[89ab]\x\{3\}-\x\{12\}$'
    return uuid =~ pattern
enddef
