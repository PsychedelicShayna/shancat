# shancat - Terminal Shannon Entropy Cat

Brief TL;DR - Displays Shannon entropy graphically using color to encode some
information, the list of which will be extended. This is an early prototype for
a much more ambitious, stateful, pager-like file analysis TUI that focuses on
entropy, byte distribution, byte categorization, statistical properties, with
Vim motions, a mini-map and the ability to zoom until you start seeing, possibly
horizontally, a color coded and color consistent hexdump.

This ambitious project I dub `shanless`; `shancat` shall walk, so `shaless` shall run!

.. well and it's also just outright useful as its own use case, where interactivity
is not desired, and you simply want to view the entropy of a file.

More documentation is coming, this is a WIP, but is stable and functional enough to 
be used as a proper tool.

### Usage:

```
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


<img width="2532" height="1503" alt="281_flamesnip_2025-12-16_22-56-57" src="https://github.com/user-attachments/assets/89a164a9-9bb8-4fba-a99b-b7cb2dc62328" />
<img width="2565" height="1559" alt="ksnip_tmp_wZglmz" src="https://github.com/user-attachments/assets/edd259ed-e701-48ec-aa39-fd0f3a1c9cad" />

<img width="2572" height="1221" alt="338_flamesnip_2025-12-20_14-40-36" src="https://github.com/user-attachments/assets/6e7b86f1-feba-44d8-9259-1edcb95f30b5" />
<img width="2555" height="1597" alt="336_flamesnip_2025-12-20_14-29-45" src="https://github.com/user-attachments/assets/e2470fba-3a76-4376-bcf6-28154126c8e7" />
<img width="2558" height="1599" alt="335_flamesnip_2025-12-20_14-28-31" src="https://github.com/user-attachments/assets/f8a1bd11-1513-4f66-b705-7cfd5558d967" />
<img width="2552" height="1599" alt="332_flamesnip_2025-12-20_12-56-28" src="https://github.com/user-attachments/assets/da3ceb14-cca2-4dec-bada-63e4c7961047" />
<img width="2556" height="1599" alt="ksnip_tmp_ByYkBl" src="https://github.com/user-attachments/assets/c93e06ba-2459-4611-a23f-7db42aacf67d" />
<img width="2551" height="1599" alt="330_flamesnip_2025-12-20_12-56-06" src="https://github.com/user-attachments/assets/7e264cf1-42ad-4fcc-832b-443e5b019a71" />
<img width="2556" height="1598" alt="ksnip_tmp_BQWwXb" src="https://github.com/user-attachments/assets/5f696b86-cf10-4448-8c4d-ddea2cb9d041" />
<img width="2553" height="1570" alt="271_flamesnip_2025-12-16_18-47-58" src="https://github.com/user-attachments/assets/28d89f8b-fa2f-4ba4-b4c1-74eb5b8d9ba6" />
<img width="1769" height="1552" alt="274_flamesnip_2025-12-16_18-49-43" src="https://github.com/user-attachments/assets/5038bae1-d9c1-4d15-9959-750c6d84eeb8" />

