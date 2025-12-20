# shancat - Shannon Entropy Visualizer for TrueColor Terminals (and legacy\*)

Imagine you're reading a very captivating README, for a very captivating util
that will very much captivate you once I captivate my screen and captivate
the capture to GitHub. You will be very captivated, I promise (:


Brief TL;DR - Displays Shannon entropy graphically using color to encode some
information, the list of which will be extended. This is an early prototype for
a much more ambitious, stateful, pager-like file analysis TUI that focuses on
entropy, byte distribution, byte categorization, statistical properties, with
Vim motions, a mini-map and the ability to zoom until you start seeing, possibly
horizontally, a color coded and color consistent hexdump.

This ambitious project I dub `shanless`; `shancat` shall walk, so `shaless` shall run!

.. well and it's also just outright useful as its own use case, where interactivity
is not desired, and you simply want to view the entropy of a file.


### Usage:
```bash
shancat -i filename

cat filename | shancat         # Equivalent
cat filename | shancat -

shancat -i 

shancat -i filename -ac        # ASCII Chart Mode (for non-truecolor terminals)
shancat -sw                    # Sets the sliding window size.
shancat -st                    # Sets the sliding window' step count.

# Also valid.
cat shancat | shancat -i - -sw 1024 -st 512 -ac -acr 540


Flags/Options List:
    -i string
      Input file path (stdin by default) (default "-")
    -st int
      Step size in bytes (default 96)
    -sw int
      Window size in bytes (default 256)
    -P
      Disallow partial windows at tail
    -c int
      Number of display columns; 0=auto(twidth)
    -ac
      Render an ASCII chart instead of using tcell.
    -acr int
      ASCII chart height (rows) (default 24)
``` 
